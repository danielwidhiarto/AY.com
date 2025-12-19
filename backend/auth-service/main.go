package main

import (
	"auth-service/internal/email"
	"auth-service/utils"
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/joho/godotenv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mojocn/base64Captcha"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/api/idtoken"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	pb "auth-service/genproto/auth"
)

var googleClientID string
var googleClientSecret string

func (s *server) LoginWithGoogle(ctx context.Context, req *pb.LoginWithGoogleRequest) (*pb.LoginResponse, error) {
	log.Printf("[AUTH SERVICE] 🔑 LoginWithGoogle request received")

	if req.IdToken == "" {
		return nil, status.Errorf(codes.InvalidArgument, "Google ID token is required")
	}

	// 1. Verifikasi Google ID Token
	validatedPayload, err := idtoken.Validate(ctx, req.IdToken, googleClientID)
	if err != nil {
		log.Printf("❌ Google ID Token validation failed: %v", err)
		return nil, status.Errorf(codes.Unauthenticated, "Invalid or expired Google ID token: %v", err)
	}

	// 2. Ekstrak informasi pengguna dari Google
	claims := validatedPayload.Claims
	googleEmail, okEmail := claims["email"].(string)
	emailVerified, _ := claims["email_verified"].(bool) // Ambil status verifikasi email dari Google
	googleName, _ := claims["name"].(string)
	googlePicture, _ := claims["picture"].(string)
	googleSub, okSub := claims["sub"].(string)

	if !okEmail || googleEmail == "" {
		return nil, status.Errorf(codes.InvalidArgument, "Valid email not found in Google token")
	}
	if !okSub || googleSub == "" {
		return nil, status.Errorf(codes.InvalidArgument, "Google User ID (sub) not found in token")
	}

	if !emailVerified {
		// Ini jarang terjadi untuk Google Sign-In standar, tapi baik untuk dicatat
		log.Printf("⚠️ Email (%s) from Google token is marked as not verified by Google. Proceeding.", googleEmail)
	}

	// 3. Deklarasi variabel untuk menampung data dari DB (gunakan pointer untuk field yang nullable)
	var (
		userID                int32
		dbName                *string // Nullable
		dbUsername            *string // Nullable (penting untuk user baru)
		dbEmail               *string // Nullable (meskipun biasanya ada jika user ada)
		dbGender              *string // Nullable
		dbDateOfBirth         *string // Nullable (disimpan sebagai string YYYY-MM-DD dari TO_CHAR)
		dbProfilePictureUrl   *string // Nullable
		dbBannerUrl           *string // Nullable
		dbSecurityQuestion    *string // Nullable
		dbSubscribeNewsletter bool    // Asumsi NOT NULL di DB, default false
		dbBio                 *string // Nullable
		dbJoinedAt            string  // Asumsi TO_CHAR menghasilkan string, NOT NULL dari DB
		dbRole                *string // Nullable
		dbIsBanned            bool    // Asumsi NOT NULL di DB
		dbIsVerified          bool    // Status premium AY.com, Asumsi NOT NULL di DB
		dbGoogleID            *string // Nullable
	)

	userExists := false
	// Query untuk mencari user berdasarkan google_id atau email
	queryUserSQL := `
        SELECT id, name, username, email, gender, TO_CHAR(date_of_birth, 'YYYY-MM-DD'), 
               profile_picture_url, banner_url, security_question, subscribe_newsletter, 
               bio, TO_CHAR(joined_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), role, is_banned, is_verified, google_id
        FROM users 
        WHERE google_id = $1 OR LOWER(email) = LOWER($2)
        ORDER BY CASE WHEN google_id = $1 THEN 0 ELSE 1 END -- Prioritaskan match google_id
        LIMIT 1
    `
	err = s.db.QueryRow(ctx, queryUserSQL, googleSub, googleEmail).Scan(
		&userID, &dbName, &dbUsername, &dbEmail, &dbGender, &dbDateOfBirth,
		&dbProfilePictureUrl, &dbBannerUrl, &dbSecurityQuestion, &dbSubscribeNewsletter,
		&dbBio, &dbJoinedAt, &dbRole, &dbIsBanned, &dbIsVerified, &dbGoogleID,
	)

	if err == nil {
		userExists = true
	} else if errors.Is(err, pgx.ErrNoRows) {
		userExists = false
		log.Printf("ℹ️ User not found in DB (Google SUB %s / Email %s). Proceeding to registration.", googleSub, googleEmail)
	} else {
		log.Printf("❌ Critical DB error querying user by google_id/email (%s/%s): %v", googleSub, googleEmail, err)
		return nil, status.Errorf(codes.Internal, "Database error while checking user existence: %v", err)
	}

	finalResponseUserEmail := googleEmail // Email yang akan digunakan untuk token & direspons

	if userExists {
		// --- PENGGUNA SUDAH ADA ---
		if dbEmail != nil {
			finalResponseUserEmail = *dbEmail
		} // Gunakan email dari DB jika ada
		log.Printf("✅ User found via Google Sign-In: DB UserID %d, DB Email %s. Using email '%s' for session.", userID, finalResponseUserEmail, finalResponseUserEmail)

		if dbIsBanned {
			return nil, status.Errorf(codes.PermissionDenied, "This account is banned.")
		}

		// Hanya update google_id jika belum ter-link atau berbeda.
		// Tidak ada update untuk name, picture, atau is_verified (status premium) AY.com.
		if dbGoogleID == nil || *dbGoogleID != googleSub {
			_, errUpdate := s.db.Exec(ctx, "UPDATE users SET google_id = $1 WHERE id = $2", googleSub, userID)
			if errUpdate != nil {
				log.Printf("⚠️ Failed to link google_id for existing user ID %d: %v", userID, errUpdate)
			} else {
				log.Printf("✅ Successfully linked google_id for user ID %d.", userID)
			}
		}
		// Jika email dari Google berbeda dengan email di DB, DAN user ditemukan berdasarkan google_id,
		// pertimbangkan untuk mengupdate email di DB (setelah validasi keunikan).
		// Untuk sekarang, kita jaga email DB tetap. Jika ingin update, tambahkan logikanya di sini.
		// Jika dbIsVerified (status premium) ingin disamakan dengan emailVerified dari Google (status verifikasi email Google)
		// maka tambahkan logika update di sini. Tapi sesuai permintaan, kita tidak sentuh dbIsVerified AY.com.

	} else {
		// --- PENGGUNA BARU (Registrasi via Google) ---
		log.Printf("🆕 New user via Google Sign-In: %s. Registering with google_id: %s", googleEmail, googleSub)

		currentName := googleName
		currentPicture := googlePicture
		// finalResponseUserEmail sudah diisi googleEmail

		// Generate username unik
		var newUsername string
		if googleName != "" {
			baseUsername := strings.ToLower(strings.ReplaceAll(googleName, " ", ""))
			if len(baseUsername) > 15 {
				baseUsername = baseUsername[:15]
			}
			tempUsername := baseUsername
			for i := 0; ; i++ {
				if i > 0 {
					tempUsername = fmt.Sprintf("%s%d", baseUsername, i)
				}
				if len(tempUsername) > 20 {
					return nil, status.Errorf(codes.Internal, "Failed to generate a unique username (too long).")
				}
				var exists bool
				errCheckUser := s.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)", tempUsername).Scan(&exists)
				if errCheckUser != nil {
					return nil, status.Errorf(codes.Internal, "Error checking username uniqueness.")
				}
				if !exists {
					newUsername = tempUsername
					break
				}
				i++ // Pastikan i bertambah untuk loop berikutnya
			}
		} else {
			emailParts := strings.Split(googleEmail, "@")
			baseUsername := emailParts[0]
			// PERLU logika pembuatan username unik yang robust di sini juga
			newUsername = baseUsername
			log.Printf("⚠️ Name not provided by Google for %s, using %s as username base for new user. Implement robust uniqueness check!", googleEmail, newUsername)
		}

		dbIsVerifiedAYcom := false // is_verified (status premium AY.com) defaultnya false untuk user baru
		dbRoleAYcom := "user"      // Role default

		// Password akan NULL karena kolom sudah di-ALTER
		// Field lain seperti gender, dob, security_question, bio, banner_url akan NULL
		insertQuery := `
            INSERT INTO users (email, name, username, profile_picture_url, google_id, is_verified, role, joined_at) 
            VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
            RETURNING id, TO_CHAR(joined_at,'YYYY-MM-DD"T"HH24:MI:SS"Z"')
        `
		// Scan hanya field yang pasti ada setelah insert minimal
		err = s.db.QueryRow(ctx, insertQuery,
			finalResponseUserEmail, currentName, newUsername, currentPicture, googleSub, dbIsVerifiedAYcom, dbRoleAYcom,
		).Scan(&userID, &dbJoinedAt)

		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
				log.Printf("❌ Failed to register new Google user %s due to unique constraint (email, username, or google_id): %v", finalResponseUserEmail, err)
				return nil, status.Errorf(codes.AlreadyExists, "An account with this Google profile or derived information (email/username) might already exist.")
			}
			log.Printf("❌ Failed to register new Google user %s: %v", finalResponseUserEmail, err)
			return nil, status.Errorf(codes.Internal, "Failed to create new user account.")
		}
		log.Printf("✅ New user (ID: %d) registered successfully via Google: %s", userID, finalResponseUserEmail)

		// Isi variabel db... dengan data yang baru dibuat untuk respons
		dbName = &currentName
		dbUsername = &newUsername
		dbEmail = &finalResponseUserEmail
		dbProfilePictureUrl = &currentPicture
		dbRole = &dbRoleAYcom
		dbIsVerified = dbIsVerifiedAYcom // Ini adalah status premium AY.com
		// dbGender, dbDateOfBirth, dll. akan nil karena tidak di-set saat insert
	}

	// 5. Buat token JWT lokal Anda
	accessToken := utils.GenerateAccessToken(finalResponseUserEmail)
	refreshToken := utils.GenerateRefreshToken(finalResponseUserEmail)

	// 6. Kembalikan LoginResponse
	// Menggunakan helper untuk mengisi pb.User dari variabel pointer
	userForResp := &pb.User{
		Id:                  fmt.Sprint(userID),
		SubscribeNewsletter: dbSubscribeNewsletter, // Ini boolean, sudah oke
		JoinedAt:            dbJoinedAt,
		IsBanned:            dbIsBanned,
		IsVerified:          dbIsVerified, // Status premium AY.com
	}
	if dbName != nil {
		userForResp.Name = *dbName
	} else if googleName != "" && !userExists {
		userForResp.Name = googleName
	} // Fallback ke googleName jika user baru dan dbName nil
	if dbUsername != nil {
		userForResp.Username = *dbUsername
	}
	if dbEmail != nil {
		userForResp.Email = *dbEmail
	} else {
		userForResp.Email = googleEmail
	} // Pastikan email selalu ada
	if dbGender != nil {
		userForResp.Gender = *dbGender
	}
	if dbDateOfBirth != nil {
		userForResp.DateOfBirth = *dbDateOfBirth
	}
	if dbProfilePictureUrl != nil {
		userForResp.ProfilePictureUrl = *dbProfilePictureUrl
	} else if googlePicture != "" && !userExists {
		userForResp.ProfilePictureUrl = googlePicture
	} // Fallback
	if dbBannerUrl != nil {
		userForResp.BannerUrl = *dbBannerUrl
	}
	if dbSecurityQuestion != nil {
		userForResp.SecurityQuestion = *dbSecurityQuestion
	}
	if dbBio != nil {
		userForResp.Bio = *dbBio
	}
	if dbRole != nil {
		userForResp.Role = *dbRole
	} else if !userExists {
		userForResp.Role = "user"
	} // Default role untuk user baru

	return &pb.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Message:      "Google login successful",
		User:         userForResp,
	}, nil
}

func loadConfig() {
	// Muat .env hanya jika tidak di produksi (misalnya)
	if os.Getenv("APP_ENV") != "production" {
		err := godotenv.Load()
		if err != nil {
			log.Println("Warning: .env file not found or error loading")
		}
	}

	googleClientID = os.Getenv("GOOGLE_CLIENT_ID")
	googleClientSecret = os.Getenv("GOOGLE_CLIENT_SECRET")

	if googleClientID == "" || googleClientSecret == "" {
		log.Fatal("FATAL ERROR: GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET environment variables must be set.")
	}
	log.Println("Google Client ID loaded.")
	// Jangan log Client Secret-nya!
}

var isBanned bool

type server struct {
	pb.UnimplementedAuthServiceServer
	db          *pgxpool.Pool
	emailSender *email.EmailSender
}

var captchaStore = base64Captcha.DefaultMemStore

func (s *server) InitiatePasswordReset(ctx context.Context, req *pb.InitiatePasswordResetRequest) (*pb.InitiatePasswordResetResponse, error) {
	log.Printf("[AUTH SERVICE] 🔄 InitiatePasswordReset request for email: %s", req.Email)

	// 1. Validasi format email (opsional, frontend mungkin sudah melakukan, tapi baik untuk double check)
	// Anda bisa menggunakan regex yang sama dengan di fungsi Register jika perlu.
	if matched, _ := regexp.MatchString(`^[\w-\.]+@([\w-]+\.)+[\w-]{2,4}$`, req.Email); !matched {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid email format")
	}

	var securityQuestion string
	var isBannedUser bool // Menggunakan nama variabel yang berbeda dari global `isBanned`

	// 2. Query database untuk mencari user dan status ban, serta security question
	err := s.db.QueryRow(ctx, `
		SELECT security_question, is_banned 
		FROM users 
		WHERE LOWER(email) = LOWER($1)
	`, req.Email).Scan(&securityQuestion, &isBannedUser)

	if err != nil {
		// Jika user tidak ditemukan
		if err.Error() == "no rows in result set" { // Lebih baik menggunakan errors.Is(err, pgx.ErrNoRows) jika Anda pakai pgx v5
			log.Printf("[AUTH SERVICE] ❓ User not found for password reset: %s", req.Email)
			return nil, status.Errorf(codes.NotFound, "Email not registered")
		}
		// Error database lainnya
		log.Printf("[AUTH SERVICE] ❌ DB error on InitiatePasswordReset for %s: %v", req.Email, err)
		return nil, status.Errorf(codes.Internal, "Failed to retrieve user data: %v", err)
	}

	// 3. Cek jika user dibanned
	if isBannedUser {
		log.Printf("[AUTH SERVICE] 🚫 Attempt to reset password for banned user: %s", req.Email)
		return nil, status.Errorf(codes.PermissionDenied, "This account is banned and cannot reset password")
	}

	if securityQuestion == "" {
		log.Printf("[AUTH SERVICE] ⚠️ No security question set for user: %s", req.Email)
		return nil, status.Errorf(codes.FailedPrecondition, "No security question is set for this account. Please contact support.")
	}

	log.Printf("[AUTH SERVICE] ✅ Security question retrieved for %s", req.Email)
	return &pb.InitiatePasswordResetResponse{
		SecurityQuestion: securityQuestion,
	}, nil
}

func (s *server) VerifySecurityAnswer(ctx context.Context, req *pb.VerifySecurityAnswerRequest) (*pb.VerifySecurityAnswerResponse, error) {
	log.Printf("[AUTH SERVICE] 🔄 VerifySecurityAnswer request for email: %s", req.Email)

	var storedSecurityAnswer string
	var isBannedUser bool

	err := s.db.QueryRow(ctx, `
		SELECT security_answer, is_banned 
		FROM users 
		WHERE LOWER(email) = LOWER($1)
	`, req.Email).Scan(&storedSecurityAnswer, &isBannedUser)

	if err != nil {
		if err.Error() == "no rows in result set" { // pgx.ErrNoRows
			log.Printf("[AUTH SERVICE] ❓ User not found for security answer verification: %s", req.Email)
			return nil, status.Errorf(codes.NotFound, "Email not registered")
		}
		log.Printf("[AUTH SERVICE] ❌ DB error on VerifySecurityAnswer for %s: %v", req.Email, err)
		return nil, status.Errorf(codes.Internal, "Failed to retrieve user data: %v", err)
	}

	if isBannedUser {
		log.Printf("[AUTH SERVICE] 🚫 Attempt to verify security answer for banned user: %s", req.Email)
		// Sebenarnya langkah InitiatePasswordReset sudah menghalangi ini, tapi double check tidak masalah.
		return &pb.VerifySecurityAnswerResponse{Success: false, Message: "Account is banned."}, nil
	}

	// PERHATIAN KEAMANAN:
	// Membandingkan jawaban keamanan secara langsung seperti ini hanya aman jika jawaban
	// disimpan dalam bentuk plain text (TIDAK DISARANKAN) atau jika jawaban adalah sesuatu
	// yang case-insensitive dan tidak memerlukan hashing.
	// Idealnya, jawaban keamanan juga di-hash saat registrasi dan dibandingkan hash-nya di sini.
	// Untuk saat ini, kita lakukan perbandingan langsung (case-insensitive).
	if strings.ToLower(req.SecurityAnswer) != strings.ToLower(storedSecurityAnswer) {
		log.Printf("[AUTH SERVICE] ❌ Incorrect security answer for %s", req.Email)
		return &pb.VerifySecurityAnswerResponse{Success: false, Message: "Incorrect security answer."}, nil
	}

	log.Printf("[AUTH SERVICE] ✅ Security answer verified for %s", req.Email)
	// Opsional: Di sini Anda bisa generate dan menyimpan token reset sementara, lalu mengirimkannya dalam response.
	// Untuk saat ini, kita buat sederhana dulu.
	return &pb.VerifySecurityAnswerResponse{Success: true, Message: "Security answer verified successfully."}, nil
}

func (s *server) ResetPassword(ctx context.Context, req *pb.ResetPasswordRequest) (*pb.ResetPasswordResponse, error) {
	log.Printf("[AUTH SERVICE] 🔄 ResetPassword request for email: %s", req.Email)

	// 1. Validasi input dasar
	if req.NewPassword == "" || req.ConfirmPassword == "" {
		return nil, status.Errorf(codes.InvalidArgument, "New password and confirmation cannot be empty")
	}
	if req.NewPassword != req.ConfirmPassword {
		return nil, status.Errorf(codes.InvalidArgument, "New passwords do not match")
	}

	// 2. Validasi kompleksitas password baru (gunakan logika yang sama dari Register)
	pw := req.NewPassword
	if len(pw) < 8 ||
		!regexp.MustCompile(`[A-Z]`).MatchString(pw) ||
		!regexp.MustCompile(`[a-z]`).MatchString(pw) ||
		!regexp.MustCompile(`[0-9]`).MatchString(pw) ||
		!regexp.MustCompile(`[^A-Za-z0-9]`).MatchString(pw) {
		return nil, status.Errorf(codes.InvalidArgument, "Password must be at least 8 characters and include upper, lower, number, and special character")
	}

	// 3. Ambil hash password lama dari DB
	var currentHashedPassword string
	var isBannedUser bool
	err := s.db.QueryRow(ctx, `
		SELECT password, is_banned 
		FROM users 
		WHERE LOWER(email) = LOWER($1)
	`, req.Email).Scan(&currentHashedPassword, &isBannedUser)

	if err != nil {
		if err.Error() == "no rows in result set" { // pgx.ErrNoRows
			log.Printf("[AUTH SERVICE] ❓ User not found for password reset: %s", req.Email)
			// Ini seharusnya tidak terjadi jika alur dari Initiate dan Verify sudah benar,
			// kecuali jika ada jeda waktu yang sangat lama dan user dihapus.
			return nil, status.Errorf(codes.NotFound, "User not found")
		}
		log.Printf("[AUTH SERVICE] ❌ DB error on ResetPassword (fetch old pass) for %s: %v", req.Email, err)
		return nil, status.Errorf(codes.Internal, "Failed to retrieve user data: %v", err)
	}

	if isBannedUser {
		log.Printf("[AUTH SERVICE] 🚫 Attempt to reset password for banned user: %s", req.Email)
		return &pb.ResetPasswordResponse{Success: false, Message: "Account is banned."}, nil
	}

	// 4. Validasi password baru tidak sama dengan password lama
	// bcrypt.CompareHashAndPassword mengembalikan nil jika cocok
	errCompare := bcrypt.CompareHashAndPassword([]byte(currentHashedPassword), []byte(req.NewPassword))
	if errCompare == nil { // Jika nil, berarti password sama
		log.Printf("[AUTH SERVICE] ⚠️ Attempt to set new password same as old for %s", req.Email)
		return nil, status.Errorf(codes.InvalidArgument, "New password cannot be the same as the old password")
	} else if errCompare != bcrypt.ErrMismatchedHashAndPassword {
		// Error lain saat compare, mungkin hash lama tidak valid (jarang terjadi)
		log.Printf("[AUTH SERVICE] ❌ Error comparing old and new passwords for %s: %v", req.Email, errCompare)
		return nil, status.Errorf(codes.Internal, "Failed to compare passwords: %v", errCompare)
	}
	// Jika errCompare adalah bcrypt.ErrMismatchedHashAndPassword, itu yang kita inginkan (password berbeda).

	// 5. Hash password baru
	newHashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("[AUTH SERVICE] ❌ Failed to hash new password for %s: %v", req.Email, err)
		return nil, status.Errorf(codes.Internal, "Failed to process new password: %v", err)
	}

	// 6. Update password di database
	_, err = s.db.Exec(ctx, `
		UPDATE users 
		SET password = $1 
		WHERE LOWER(email) = LOWER($2)
	`, string(newHashedPassword), req.Email)

	if err != nil {
		log.Printf("[AUTH SERVICE] ❌ Failed to update password for %s: %v", req.Email, err)
		return nil, status.Errorf(codes.Internal, "Failed to update password: %v", err)
	}

	log.Printf("[AUTH SERVICE] ✅ Password reset successfully for %s", req.Email)
	return &pb.ResetPasswordResponse{Success: true, Message: "Password reset successfully."}, nil
}

func (s *server) SendNewsletter(ctx context.Context, req *pb.NewsletterRequest) (*pb.NewsletterResponse, error) {
	rows, err := s.db.Query(ctx, `SELECT email FROM users WHERE subscribe_newsletter = true AND is_banned = false`)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to query subscribed users: %v", err)
	}
	defer rows.Close()

	var count int
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			log.Printf("Failed to scan email: %v", err)
			continue
		}

		// kirim email (async biar cepat)
		go func(target string) {
			err := s.emailSender.SendEmail(target, req.Subject, req.Content)
			if err != nil {
				log.Printf("❌ Failed to send newsletter to %s: %v", target, err)
			} else {
				log.Printf("✅ Newsletter sent to %s", target)
			}
		}(email)

		count++
	}

	return &pb.NewsletterResponse{
		Message: fmt.Sprintf("Newsletter sent to %d subscribed users", count),
	}, nil
}

func (s *server) GenerateCaptcha(ctx context.Context, _ *emptypb.Empty) (*pb.CaptchaResponse, error) {
	driver := base64Captcha.NewDriverDigit(80, 240, 5, 0.7, 80)
	captcha := base64Captcha.NewCaptcha(driver, captchaStore)

	id, b64s, _, err := captcha.Generate()
	if err != nil {
		return nil, err
	}

	return &pb.CaptchaResponse{
		CaptchaId:   id,
		ImageBase64: b64s,
	}, nil
}

func (s *server) GetUserByUsername(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	var (
		id, name, username, email, gender, dobRaw, bannerUrl, profilePicture string
		securityQuestion, bio, joinedAt, role                                string
		isSubscribed, isBanned, isVerified, isPrivate                        bool // ✅ ADD isPrivate
	)

	err := s.db.QueryRow(ctx, `
        SELECT
            id::text,
            name,
            username,
            email,
            gender,
            TO_CHAR(date_of_birth, 'YYYY-MM-DD'),
            banner_url,
            profile_picture_url,
            security_question,
            bio,
            TO_CHAR(joined_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
            role,
            subscribe_newsletter,
            is_banned,
            is_verified,
            is_private  -- ✅ ADD THIS
        FROM users
        WHERE LOWER(username) = LOWER($1)
    `, req.Username).Scan(
		&id,
		&name,
		&username,
		&email,
		&gender,
		&dobRaw,
		&bannerUrl,
		&profilePicture,
		&securityQuestion,
		&bio,
		&joinedAt,
		&role,
		&isSubscribed,
		&isBanned,
		&isVerified,
		&isPrivate, // ✅ ADD THIS
	)

	if err != nil {
		return nil, status.Error(codes.NotFound, "User not found")
	}

	return &pb.User{
		Id:                  id,
		Name:                name,
		Username:            username,
		Email:               email,
		Gender:              gender,
		DateOfBirth:         dobRaw,
		BannerUrl:           bannerUrl,
		ProfilePictureUrl:   profilePicture,
		SecurityQuestion:    securityQuestion,
		Bio:                 bio,
		JoinedAt:            joinedAt,
		Role:                role,
		SubscribeNewsletter: isSubscribed,
		IsBanned:            isBanned,
		IsVerified:          isVerified,
		IsPrivate:           isPrivate, // ✅ ADD THIS
		FollowingCount:      0,
		FollowerCount:       0,
	}, nil
}

func (s *server) FollowUser(ctx context.Context, req *pb.FollowRequest) (*pb.FollowResponse, error) {
	_, err := s.db.Exec(ctx, `
		INSERT INTO follows (follower_id, following_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`, req.FollowerId, req.FollowingId)

	if err != nil {
		log.Println("❌ Follow error:", err)
		return nil, status.Error(codes.Internal, "Failed to follow user")
	}

	return &pb.FollowResponse{Message: "Followed successfully"}, nil
}

func (s *server) UnfollowUser(ctx context.Context, req *pb.UnfollowRequest) (*pb.UnfollowResponse, error) {
	_, err := s.db.Exec(ctx, `
		DELETE FROM follows WHERE follower_id = $1 AND following_id = $2
	`, req.FollowerId, req.FollowingId)

	if err != nil {
		log.Println("❌ Unfollow error:", err)
		return nil, status.Error(codes.Internal, "Failed to unfollow user")
	}

	return &pb.UnfollowResponse{Message: "Unfollowed successfully"}, nil
}

func (s *server) SubmitUserReport(ctx context.Context, req *pb.SubmitUserReportRequest) (*pb.UserReportResponse, error) {
	query := `
		INSERT INTO user_reports (reporter_user_id, reported_user_id, reason)
		VALUES ($1, $2, $3)
	`

	_, err := s.db.Exec(ctx, query, req.ReporterUserId, req.ReportedUserId, req.Reason)
	if err != nil {
		log.Println("❌ SubmitUserReport error:", err)
		return nil, status.Errorf(codes.Internal, "failed to submit report")
	}

	return &pb.UserReportResponse{Message: "Report submitted"}, nil
}

func (s *server) UpdateUserReportStatus(ctx context.Context, req *pb.UpdateUserReportStatusRequest) (*pb.UserReportResponse, error) {
	// 1. Ambil reported_user_id dari report ID
	var reportedUserID int32
	var reporterEmail string
	err := s.db.QueryRow(ctx, `
	SELECT reported_user_id, u.email
	FROM user_reports r
	JOIN users u ON u.id = r.reporter_user_id
	WHERE r.id = $1
	`, req.ReportId).Scan(&reportedUserID, &reporterEmail)

	if err != nil {
		return nil, status.Errorf(codes.NotFound, "Report not found")
	}

	// 2. Update status laporan
	_, err = s.db.Exec(ctx, `UPDATE user_reports SET status = $1 WHERE id = $2`, req.Status.String(), req.ReportId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to update report status")
	}

	// 3. Jika APPROVED → ban user
	if req.Status == pb.ReportStatus_REPORT_APPROVED {
		_, err = s.db.Exec(ctx, `UPDATE users SET is_banned = true WHERE id = $1`, reportedUserID)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "Failed to ban user")
		}
		subject := "✅ Your Report Has Been Approved"
		body := fmt.Sprintf(
			"Hi,\n\nYour report (ID: %s) has been reviewed and approved. Thanks for keeping our platform safe.\n\n– AY.com",
			req.ReportId,
		)
		go s.emailSender.SendEmail(reporterEmail, subject, body)
	}

	return &pb.UserReportResponse{Message: "Report status updated"}, nil
}

func (s *server) ListNewsletterSubscribers(ctx context.Context, _ *emptypb.Empty) (*pb.ListUsersResponse, error) {
	rows, err := s.db.Query(ctx, `
	SELECT id::text, name, email, username, is_banned, subscribe_newsletter
	FROM users
	WHERE subscribe_newsletter = true AND is_banned = false
	`)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Query failed: %v", err)
	}
	defer rows.Close()

	var users []*pb.UserForAdmin
	for rows.Next() {
		var u pb.UserForAdmin
		err := rows.Scan(
			&u.Id,
			&u.Name,
			&u.Email,
			&u.Username,
			&u.IsBanned,
			&u.SubscribeNewsletter, // ✅ tambahkan ini
		)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "Scan error: %v", err)
		}
		users = append(users, &u)
	}

	return &pb.ListUsersResponse{Users: users}, nil
}

func (s *server) GetUsersById(ctx context.Context, req *pb.GetUsersByIdRequest) (*pb.GetUsersByIdResponse, error) {
	if len(req.UserIds) == 0 {
		return &pb.GetUsersByIdResponse{Users: []*pb.UserSummary{}}, nil
	}
	query := `
        SELECT id, name, username, profile_picture_url
        FROM users
        WHERE id = ANY($1)
    `
	log.Printf("[GetUsersById] Fetching users for IDs: %#v", req.UserIds)
	rows, err := s.db.Query(ctx, query, req.UserIds)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Query failed: %v", err)
	}
	defer rows.Close()

	var users []*pb.UserSummary
	for rows.Next() {
		var u pb.UserSummary
		var id int32
		if err := rows.Scan(&id, &u.Name, &u.Username, &u.ProfilePictureUrl); err != nil {
			return nil, status.Errorf(codes.Internal, "Scan error: %v", err)
		}
		u.Id = fmt.Sprint(id)

		// --- [ Tambahan: Fetch follower_count ] ---
		var followerCount int32
		log.Printf("[GetUsersById] Query follower count for user_id: %d", id)
		err2 := s.db.QueryRow(ctx,
			`SELECT COUNT(*) FROM follows WHERE following_id = $1`, id,
		).Scan(&followerCount)
		if err2 != nil {
			log.Printf("[GetUsersById] Error fetching follower_count for user_id %d: %v", id, err2)
			followerCount = 0
		}
		log.Printf("[GetUsersById] user_id %d follower_count: %d", id, followerCount)
		u.FollowerCount = followerCount
		// -------------------------------------------

		users = append(users, &u)
	}
	return &pb.GetUsersByIdResponse{Users: users}, nil
}

func (s *server) ListUserReports(ctx context.Context, _ *emptypb.Empty) (*pb.ListUserReportsResponse, error) {
	rows, err := s.db.Query(ctx, `
	SELECT 
		r.id,
		r.reporter_user_id,
		u1.username,
		r.reported_user_id,
		u2.username,
		r.reason,
		r.status,
		TO_CHAR(r.created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
	FROM user_reports r
	JOIN users u1 ON r.reporter_user_id = u1.id
	JOIN users u2 ON r.reported_user_id = u2.id
	ORDER BY r.created_at DESC
	`)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list reports: %v", err)
	}
	defer rows.Close()

	var reports []*pb.UserReport
	for rows.Next() {
		var r pb.UserReport
		var status string
		if err := rows.Scan(
			&r.Id, &r.ReporterUserId, &r.ReporterUsername,
			&r.ReportedUserId, &r.ReportedUsername,
			&r.Reason, &status, &r.CreatedAt,
		); err != nil {
			log.Println("❌ Failed to scan report row:", err)
			continue
		}
		// Map status string to enum
		r.Status = mapReportStatus(status)
		reports = append(reports, &r)
	}

	return &pb.ListUserReportsResponse{Reports: reports}, nil
}

func mapReportStatus(s string) pb.ReportStatus {
	switch s {
	case "REPORT_APPROVED":
		return pb.ReportStatus_REPORT_APPROVED
	case "REPORT_REJECTED":
		return pb.ReportStatus_REPORT_REJECTED
	default:
		return pb.ReportStatus_REPORT_PENDING
	}
}

func (s *server) CountFollowers(ctx context.Context, req *pb.CountFollowersRequest) (*pb.CountFollowersResponse, error) {
	var followers int32
	var following int32

	err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM follows WHERE following_id = $1`, req.UserId).Scan(&followers)
	if err != nil {
		return nil, status.Error(codes.Internal, "Failed to count followers")
	}

	err = s.db.QueryRow(ctx, `SELECT COUNT(*) FROM follows WHERE follower_id = $1`, req.UserId).Scan(&following)
	if err != nil {
		return nil, status.Error(codes.Internal, "Failed to count following")
	}

	return &pb.CountFollowersResponse{
		FollowerCount:  followers,
		FollowingCount: following,
	}, nil
}

func (s *server) CheckFollow(ctx context.Context, req *pb.CheckFollowRequest) (*pb.CheckFollowResponse, error) {
	var exists bool
	err := s.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM follows
			WHERE follower_id = $1 AND following_id = $2
		)
	`, req.FollowerId, req.FollowingId).Scan(&exists)

	if err != nil {
		log.Println("❌ CheckFollow error:", err)
		return nil, status.Error(codes.Internal, "Failed to check follow status")
	}

	return &pb.CheckFollowResponse{IsFollowing: exists}, nil
}

func (s *server) SearchUsers(ctx context.Context, req *pb.SearchUsersRequest) (*pb.SearchUsersResponse, error) {
	query := strings.ToLower(req.Query)

	// Ambil kandidat user dari DB - exclude blocked users
	// Untuk sekarang, kita belum punya current_user_id di request
	// Jadi kita query semua users dulu, nanti filtering blocked di frontend
	rows, err := s.db.Query(ctx, `
        SELECT id, name, username, profile_picture_url
        FROM users
        WHERE (LOWER(username) ILIKE $1 OR LOWER(name) ILIKE $1)
        AND is_banned = false
        LIMIT 50
    `, "%"+query+"%")

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type scored struct {
		user  *pb.UserSummary
		score int
	}
	var scoredUsers []scored

	for rows.Next() {
		var u pb.UserSummary
		if err := rows.Scan(&u.Id, &u.Name, &u.Username, &u.ProfilePictureUrl); err != nil {
			return nil, err
		}

		// Hitung fuzzy distance (Damerau-Levenshtein)
		score := utils.DamerauLevenshtein(strings.ToLower(u.Username), query)
		scoredUsers = append(scoredUsers, scored{user: &u, score: score})
		fmt.Printf("🔍 User: %s | DL Score vs '%s': %d\n", u.Username, query, score)
	}

	// Urutkan berdasarkan skor (semakin kecil semakin mirip)
	sort.Slice(scoredUsers, func(i, j int) bool {
		return scoredUsers[i].score < scoredUsers[j].score
	})

	// Ambil top 20 hasil
	var final []*pb.UserSummary
	for i := 0; i < len(scoredUsers) && i < 20; i++ {
		final = append(final, scoredUsers[i].user)
	}

	return &pb.SearchUsersResponse{Users: final}, nil
}

func (s *server) GetMyProfile(ctx context.Context, _ *emptypb.Empty) (*pb.User, error) {
	email, err := utils.ExtractEmailFromContext(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "Invalid token")
	}

	var (
		name, username, profilePicture, gender, dobRaw, bannerUrl, securityQuestion string
		bio, joinedAt                                                               string
		isSubscribed, isBanned, isVerified, isPrivate                               bool // ✅ ADD isPrivate
		role                                                                        string
	)

	err = s.db.QueryRow(ctx, `
        SELECT
            name,
            username,
            profile_picture_url,
            gender,
            TO_CHAR(date_of_birth, 'YYYY-MM-DD'),
            banner_url,
            security_question,
            bio,
            TO_CHAR(joined_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
            subscribe_newsletter,
            role,
            is_banned,
            is_verified,
            is_private  -- ✅ ADD THIS
        FROM users
        WHERE LOWER(email) = LOWER($1)
    `, email).Scan(
		&name,
		&username,
		&profilePicture,
		&gender,
		&dobRaw,
		&bannerUrl,
		&securityQuestion,
		&bio,
		&joinedAt,
		&isSubscribed,
		&role,
		&isBanned,
		&isVerified,
		&isPrivate, // ✅ ADD THIS
	)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "DB error: %v", err)
	}

	return &pb.User{
		Id:                  "",
		Name:                name,
		Username:            username,
		Email:               email,
		Gender:              gender,
		DateOfBirth:         dobRaw,
		ProfilePictureUrl:   profilePicture,
		BannerUrl:           bannerUrl,
		SecurityQuestion:    securityQuestion,
		SubscribeNewsletter: isSubscribed,
		Bio:                 bio,
		JoinedAt:            joinedAt,
		Role:                role,
		IsBanned:            isBanned,
		IsVerified:          isVerified,
		IsPrivate:           isPrivate, // ✅ ADD THIS
	}, nil
}

func (s *server) UpdateProfile(ctx context.Context, req *pb.UpdateProfileRequest) (*pb.UpdateProfileResponse, error) {
	currentUserEmail, err := utils.ExtractEmailFromContext(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "Invalid token: %v", err)
	}

	var setClauses []string
	var args []any
	paramCount := 1
	emailChangedInThisRequest := false

	addClause := func(field string, value any) {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", field, paramCount))
		args = append(args, value)
		paramCount++
	}

	// Penanganan untuk field string (bukan optional)
	if req.Name != "" {
		addClause("name", req.Name)
	}
	if req.Username != "" {
		addClause("username", req.Username)
	}

	// Penanganan untuk email (string, bukan optional)
	if req.Email != "" && strings.ToLower(req.Email) != strings.ToLower(currentUserEmail) {
		newEmail := strings.ToLower(req.Email)
		if matched, _ := regexp.MatchString(`^[\w-\.]+@([\w-]+\.)+[\w-]{2,4}$`, newEmail); !matched {
			return nil, status.Errorf(codes.InvalidArgument, "Invalid new email format")
		}
		var emailExists bool
		errDb := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email) = LOWER($1) AND LOWER(email) != LOWER($2))`, newEmail, currentUserEmail).Scan(&emailExists)
		if errDb != nil {
			log.Printf("Error checking new email uniqueness for %s: %v", newEmail, errDb)
			return nil, status.Errorf(codes.Internal, "Failed to verify new email uniqueness")
		}
		if emailExists {
			return nil, status.Errorf(codes.AlreadyExists, "New email address is already in use by another account")
		}
		addClause("email", newEmail)
		emailChangedInThisRequest = true
	}

	if req.Gender != "" {
		addClause("gender", req.Gender)
	}
	if req.DateOfBirth != "" {
		// Validasi format tanggal lahir YYYY-MM-DD jika perlu
		// _, errDate := time.Parse("2006-01-02", req.DateOfBirth)
		// if errDate != nil {
		// 	return nil, status.Errorf(codes.InvalidArgument, "Invalid date_of_birth format. Use YYYY-MM-DD.")
		// }
		addClause("date_of_birth", req.DateOfBirth)
	}
	// Untuk bio, jika di proto adalah `string bio`, maka tidak bisa nil.
	// Jika Anda ingin bio bisa dikosongkan (update ke string kosong), maka cukup addClause.
	// Jika Anda hanya mau update jika req.Bio tidak kosong, maka: if req.Bio != "" { addClause("bio", req.Bio) }
	// Sesuai komentar Anda sebelumnya "Bio bisa string kosong", maka kita selalu update:
	addClause("bio", req.Bio) // Selalu update bio, bisa jadi string kosong

	if req.SecurityQuestion != "" {
		addClause("security_question", req.SecurityQuestion)
	}
	if req.SecurityAnswer != "" {
		addClause("security_answer", req.SecurityAnswer)
	} // Pertimbangkan keamanan penyimpanan

	addClause("subscribe_newsletter", req.SubscribeNewsletter) // req.SubscribeNewsletter adalah bool

	addClause("is_private", req.IsPrivate) // Always update is_private

	if req.ProfilePictureUrl != "" {
		addClause("profile_picture_url", req.ProfilePictureUrl)
	}
	if req.BannerUrl != "" {
		addClause("banner_url", req.BannerUrl)
	}

	// Logika untuk perubahan password (req.Password dan req.CurrentPassword adalah optional string / *string)
	if req.Password != nil && *req.Password != "" {
		newPass := *req.Password
		if req.CurrentPassword == nil || *req.CurrentPassword == "" {
			return nil, status.Errorf(codes.InvalidArgument, "Current password is required to set a new password")
		}
		currentPassInput := *req.CurrentPassword

		var storedHashedPassword string
		errDb := s.db.QueryRow(ctx, "SELECT password FROM users WHERE LOWER(email) = LOWER($1)", currentUserEmail).Scan(&storedHashedPassword)
		if errDb != nil {
			if errors.Is(errDb, pgx.ErrNoRows) {
				log.Printf("User %s not found when trying to update password.", currentUserEmail)
				return nil, status.Errorf(codes.NotFound, "User not found")
			}
			log.Printf("Failed to retrieve current password for user %s: %v", currentUserEmail, errDb)
			return nil, status.Errorf(codes.Internal, "Failed to verify current password details")
		}

		errCompare := bcrypt.CompareHashAndPassword([]byte(storedHashedPassword), []byte(currentPassInput))
		if errCompare != nil {
			log.Printf("Incorrect current password for user %s", currentUserEmail)
			return nil, status.Errorf(codes.Unauthenticated, "Incorrect current password")
		}

		if currentPassInput == newPass {
			return nil, status.Errorf(codes.InvalidArgument, "New password cannot be the same as the current password.")
		}

		if len(newPass) < 8 ||
			!regexp.MustCompile(`[A-Z]`).MatchString(newPass) ||
			!regexp.MustCompile(`[a-z]`).MatchString(newPass) ||
			!regexp.MustCompile(`[0-9]`).MatchString(newPass) ||
			!regexp.MustCompile(`[^A-Za-z0-9]`).MatchString(newPass) {
			return nil, status.Errorf(codes.InvalidArgument, "New password does not meet complexity requirements: at least 8 chars, 1 uppercase, 1 lowercase, 1 number, 1 special character.")
		}

		newHashedPasswordBytes, errHash := bcrypt.GenerateFromPassword([]byte(newPass), bcrypt.DefaultCost)
		if errHash != nil {
			log.Printf("Failed to hash new password for user %s: %v", currentUserEmail, errHash)
			return nil, status.Errorf(codes.Internal, "Failed to process new password")
		}
		addClause("password", string(newHashedPasswordBytes))
		// Mengubah password sebaiknya juga dianggap sebagai perubahan kredensial signifikan
		emailChangedInThisRequest = true // Atau gunakan variabel lain misal `credentialsChanged`
	}

	if len(setClauses) == 0 {
		return &pb.UpdateProfileResponse{Message: "No fields provided to update", EmailChangedRequiresRelogin: false}, nil
	}

	finalArgs := make([]any, len(args))
	copy(finalArgs, args)
	finalArgs = append(finalArgs, currentUserEmail)

	query := fmt.Sprintf("UPDATE users SET %s WHERE LOWER(email) = LOWER($%d)",
		strings.Join(setClauses, ", "),
		paramCount,
	)

	log.Printf("Executing UpdateProfile query: %s for user %s", query, currentUserEmail)

	commandTag, errDbExecute := s.db.Exec(ctx, query, finalArgs...)
	if errDbExecute != nil {
		if strings.Contains(errDbExecute.Error(), "users_username_key") {
			return nil, status.Errorf(codes.AlreadyExists, "Username already taken")
		}
		if emailChangedInThisRequest && strings.Contains(errDbExecute.Error(), "users_email_key") { // Hanya relevan jika email diubah
			return nil, status.Errorf(codes.AlreadyExists, "New email address is already in use")
		}
		log.Printf("UpdateProfile failed for user %s: %v", currentUserEmail, errDbExecute)
		return nil, status.Errorf(codes.Internal, "Profile update failed")
	}

	if commandTag.RowsAffected() == 0 {
		log.Printf("No rows updated for user %s, possibly email mismatch in WHERE clause or user deleted.", currentUserEmail)
		return nil, status.Errorf(codes.NotFound, "User profile not found for update, please relogin.")
	}

	log.Printf("Profile updated successfully for user %s", currentUserEmail)
	return &pb.UpdateProfileResponse{
		Message:                     "Profile updated successfully.",
		EmailChangedRequiresRelogin: emailChangedInThisRequest,
	}, nil
}

func ifPasswordSet(pw *string, clause string) string {
	if pw != nil && *pw != "" {
		return clause
	}
	return ""
}

func (s *server) BlockUser(ctx context.Context, req *pb.BlockUserRequest) (*pb.BlockUserResponse, error) {
	log.Printf("[AUTH SERVICE] 🚫 BlockUser request: %s blocking %s", req.BlockerUserId, req.BlockedUserId)

	// 1. Validasi user tidak bisa block diri sendiri
	if req.BlockerUserId == req.BlockedUserId {
		return nil, status.Errorf(codes.InvalidArgument, "Cannot block yourself")
	}

	// 2. Cek apakah kedua user exist
	var blockerExists, blockedExists bool
	err := s.db.QueryRow(ctx, `
        SELECT 
            EXISTS(SELECT 1 FROM users WHERE id = $1 AND is_banned = false),
            EXISTS(SELECT 1 FROM users WHERE id = $2 AND is_banned = false)
    `, req.BlockerUserId, req.BlockedUserId).Scan(&blockerExists, &blockedExists)

	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to verify users: %v", err)
	}
	if !blockerExists || !blockedExists {
		return nil, status.Errorf(codes.NotFound, "One or both users not found or banned")
	}

	// 3. Insert block relationship (ON CONFLICT DO NOTHING jika sudah ada)
	_, err = s.db.Exec(ctx, `
        INSERT INTO blocked_users (blocker_user_id, blocked_user_id, reason)
        VALUES ($1, $2, $3)
        ON CONFLICT (blocker_user_id, blocked_user_id) DO NOTHING
    `, req.BlockerUserId, req.BlockedUserId, req.Reason)

	if err != nil {
		log.Printf("❌ BlockUser error: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to block user: %v", err)
	}

	log.Printf("✅ User %s successfully blocked %s", req.BlockerUserId, req.BlockedUserId)
	return &pb.BlockUserResponse{
		Success: true,
		Message: "User blocked successfully",
	}, nil
}

func (s *server) UnblockUser(ctx context.Context, req *pb.UnblockUserRequest) (*pb.UnblockUserResponse, error) {
	log.Printf("[AUTH SERVICE] 🔓 UnblockUser request: %s unblocking %s", req.BlockerUserId, req.BlockedUserId)

	// Delete block relationship
	result, err := s.db.Exec(ctx, `
        DELETE FROM blocked_users 
        WHERE blocker_user_id = $1 AND blocked_user_id = $2
    `, req.BlockerUserId, req.BlockedUserId)

	if err != nil {
		log.Printf("❌ UnblockUser error: %v", err)
		return nil, status.Errorf(codes.Internal, "Failed to unblock user: %v", err)
	}

	if result.RowsAffected() == 0 {
		return &pb.UnblockUserResponse{
			Success: false,
			Message: "User was not blocked or block relationship not found",
		}, nil
	}

	log.Printf("✅ User %s successfully unblocked %s", req.BlockerUserId, req.BlockedUserId)
	return &pb.UnblockUserResponse{
		Success: true,
		Message: "User unblocked successfully",
	}, nil
}

func (s *server) GetBlockedUsers(ctx context.Context, req *pb.GetBlockedUsersRequest) (*pb.GetBlockedUsersResponse, error) {
	log.Printf("[AUTH SERVICE] 📋 GetBlockedUsers request for user: %s", req.UserId)

	// Set default pagination
	page := req.Page
	limit := req.Limit
	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	offset := (page - 1) * limit

	// Query blocked users dengan join ke tabel users
	rows, err := s.db.Query(ctx, `
        SELECT 
            u.id::text,
            u.username,
            u.name,
            u.profile_picture_url,
            TO_CHAR(b.blocked_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
            COALESCE(b.reason, '')
        FROM blocked_users b
        JOIN users u ON u.id = b.blocked_user_id
        WHERE b.blocker_user_id = $1 AND u.is_banned = false
        ORDER BY b.blocked_at DESC
        LIMIT $2 OFFSET $3
    `, req.UserId, limit, offset)

	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to query blocked users: %v", err)
	}
	defer rows.Close()

	var blockedUsers []*pb.BlockedUser
	for rows.Next() {
		var bu pb.BlockedUser
		if err := rows.Scan(
			&bu.UserId,
			&bu.Username,
			&bu.Name,
			&bu.ProfilePictureUrl,
			&bu.BlockedAt,
			&bu.Reason,
		); err != nil {
			log.Printf("❌ Error scanning blocked user: %v", err)
			continue
		}
		blockedUsers = append(blockedUsers, &bu)
	}

	// Get total count
	var totalCount int32
	err = s.db.QueryRow(ctx, `
        SELECT COUNT(*) 
        FROM blocked_users b
        JOIN users u ON u.id = b.blocked_user_id
        WHERE b.blocker_user_id = $1 AND u.is_banned = false
    `, req.UserId).Scan(&totalCount)

	if err != nil {
		log.Printf("❌ Error getting total blocked users count: %v", err)
		totalCount = 0
	}

	return &pb.GetBlockedUsersResponse{
		BlockedUsers: blockedUsers,
		TotalCount:   totalCount,
		Success:      true,
		Message:      fmt.Sprintf("Found %d blocked users", len(blockedUsers)),
	}, nil
}

func (s *server) CheckBlockStatus(ctx context.Context, req *pb.CheckBlockStatusRequest) (*pb.CheckBlockStatusResponse, error) {
	log.Printf("[AUTH SERVICE] 🔍 CheckBlockStatus between users: %s and %s", req.UserId_1, req.UserId_2)

	var user1BlockedUser2, user2BlockedUser1 bool

	// Check if user1 blocked user2
	err := s.db.QueryRow(ctx, `
        SELECT EXISTS(
            SELECT 1 FROM blocked_users 
            WHERE blocker_user_id = $1 AND blocked_user_id = $2
        )
    `, req.UserId_1, req.UserId_2).Scan(&user1BlockedUser2)

	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to check block status: %v", err)
	}

	// Check if user2 blocked user1
	err = s.db.QueryRow(ctx, `
        SELECT EXISTS(
            SELECT 1 FROM blocked_users 
            WHERE blocker_user_id = $1 AND blocked_user_id = $2
        )
    `, req.UserId_2, req.UserId_1).Scan(&user2BlockedUser1)

	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to check reverse block status: %v", err)
	}

	isBlocked := user1BlockedUser2 || user2BlockedUser1

	return &pb.CheckBlockStatusResponse{
		IsBlocked:         isBlocked,
		User1BlockedUser2: user1BlockedUser2,
		User2BlockedUser1: user2BlockedUser1,
	}, nil
}

func (s *server) VerifyCaptcha(ctx context.Context, req *pb.CaptchaVerifyRequest) (*pb.CaptchaVerifyResponse, error) {
	ok := captchaStore.Verify(req.CaptchaId, req.Value, true)
	if !ok {
		return &pb.CaptchaVerifyResponse{
			Success: false,
			Message: "Invalid captcha",
		}, nil
	}
	return &pb.CaptchaVerifyResponse{
		Success: true,
		Message: "Captcha verified successfully!",
	}, nil
}

func (s *server) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	log.Printf("[AUTH SERVICE] 🔐 Login request: %s", req.Email)

	var (
		userID                              int32
		hashedPassword                      string
		name, username                      string
		profilePicture                      string
		gender                              string
		dobRaw, bannerUrl                   string
		securityQuestion                    string
		bio, joinedAt                       string
		isVerified, isSubscribed, isPrivate bool // ✅ ADD isPrivate
		role                                string
		isBanned                            bool
	)

	err := s.db.QueryRow(ctx, `
        SELECT id, password, name, username, profile_picture_url, gender,
       TO_CHAR(date_of_birth,'YYYY-MM-DD'), banner_url, security_question,
       bio, TO_CHAR(joined_at,'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
       is_verified, subscribe_newsletter, role, is_banned, is_private  -- ✅ ADD is_private
        FROM users
        WHERE LOWER(email)=LOWER($1)
    `, req.Email).Scan(
		&userID,
		&hashedPassword,
		&name,
		&username,
		&profilePicture,
		&gender,
		&dobRaw,
		&bannerUrl,
		&securityQuestion,
		&bio,
		&joinedAt,
		&isVerified, &isSubscribed, &role, &isBanned, &isPrivate, // ✅ ADD isPrivate
	)
	if err != nil {
		log.Println("❌ User not found or DB error:", err)
		return nil, err
	}

	if isBanned {
		log.Println("🚫 User is banned:", req.Email)
		return &pb.LoginResponse{
			Message: "Akun Anda telah diblokir oleh admin.",
		}, nil
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(req.Password)); err != nil {
		log.Println("❌ Password mismatch")
		return &pb.LoginResponse{
			Message: "Invalid email or password",
		}, nil
	}

	// ✅ Generate JWT tokens
	accessToken := utils.GenerateAccessToken(req.Email)
	refreshToken := utils.GenerateRefreshToken(req.Email)

	log.Println("✅ Login success:", req.Email)

	return &pb.LoginResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			Message:      "Login successful",
			User: &pb.User{
				Id:                  fmt.Sprint(userID),
				Name:                name,
				Username:            username,
				Email:               req.Email,
				Gender:              gender,
				DateOfBirth:         dobRaw,
				ProfilePictureUrl:   profilePicture,
				BannerUrl:           bannerUrl,
				SecurityQuestion:    securityQuestion,
				SubscribeNewsletter: isSubscribed,
				Bio:                 bio,
				JoinedAt:            joinedAt,
				Role:                role, // ✅ tambahkan ini
				IsBanned:            isBanned,
				IsVerified:          isVerified,
				IsPrivate:           isPrivate, // ✅ ADD THIS
			},
		},
		nil
}

func (s *server) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	log.Println("[AUTH SERVICE] 🔄 Register() triggered")
	log.Printf("[AUTH SERVICE] ✅ Incoming request: %+v\n", req)

	// Validasi nama
	if matched, _ := regexp.MatchString("^[A-Za-z\\s]{4,}$", req.Name); !matched {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid name format")
	}

	// Validasi username
	if matched, _ := regexp.MatchString("^[a-zA-Z0-9_]{3,20}$", req.Username); !matched {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid username format")
	}

	// Validasi email
	if matched, _ := regexp.MatchString("^[^\\s@]+@[^\\s@]+\\.[a-zA-Z]{2,}$", req.Email); !matched {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid email format")
	}

	// Validasi gender
	if req.Gender != "male" && req.Gender != "female" {
		return nil, status.Errorf(codes.InvalidArgument, "Gender must be 'male' or 'female'")
	}

	// Validasi password
	pw := req.Password
	if len(pw) < 8 ||
		!regexp.MustCompile(`[A-Z]`).MatchString(pw) ||
		!regexp.MustCompile(`[a-z]`).MatchString(pw) ||
		!regexp.MustCompile(`[0-9]`).MatchString(pw) ||
		!regexp.MustCompile(`[^A-Za-z0-9]`).MatchString(pw) {
		return nil, status.Errorf(codes.InvalidArgument, "Password must be at least 8 characters and include upper, lower, number, and special character")
	}

	// Validasi security
	if req.SecurityQuestion == "" || req.SecurityAnswer == "" {
		return nil, status.Errorf(codes.InvalidArgument, "Security question and answer are required")
	}

	// Validasi umur
	dob, err := time.Parse("2006-01-02", req.DateOfBirth)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid date format")
	}
	if time.Now().AddDate(-13, 0, 0).Before(dob) {
		return nil, status.Errorf(codes.InvalidArgument, "You must be at least 13 years old to register")
	}

	// Cek duplikasi
	var usernameExists, emailExists bool
	err = s.db.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM users WHERE username = $1),
		       EXISTS(SELECT 1 FROM users WHERE LOWER(email) = LOWER($2))
	`, req.Username, req.Email).Scan(&usernameExists, &emailExists)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to check user existence: %v", err)
	}
	if usernameExists {
		return &pb.RegisterResponse{Message: "Username already taken"}, nil
	}
	if emailExists {
		return &pb.RegisterResponse{Message: "Email already registered"}, nil
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to hash password")
	}

	// Insert user
	_, err = s.db.Exec(ctx, `
		INSERT INTO users (
			username, name, email, password, gender,
			date_of_birth, profile_picture_url, banner_url,
			security_question, security_answer,
			is_verified, subscribe_newsletter, role
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,false,$11,'user')
	`, req.Username, req.Name, req.Email, string(hashedPassword), req.Gender,
		dob, req.ProfilePictureUrl, req.BannerUrl,
		req.SecurityQuestion, req.SecurityAnswer,
		req.SubscribeNewsletter,
	)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to insert user: %v", err)
	}

	// Generate code & save
	verificationCode := utils.GenerateVerificationCode()
	_, err = s.db.Exec(ctx, `
		INSERT INTO verifications (email, code, expires_at)
		VALUES ($1, $2, NOW() + INTERVAL '5 minutes')
	`, req.Email, verificationCode)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to insert verification code: %v", err)
	}

	// Kirim email kode
	if err := s.emailSender.SendVerificationCode(req.Email, verificationCode); err != nil {
		log.Println("[AUTH SERVICE] Failed to send verification:", err)
	}

	return &pb.RegisterResponse{
		Message: "Register success! Please check your email to verify your account.",
	}, nil
}

func (s *server) VerifyCode(ctx context.Context, req *pb.VerifyCodeRequest) (*pb.VerifyCodeResponse, error) {
	var dbCode string
	var expiresAt time.Time

	err := s.db.QueryRow(ctx, `
        SELECT code, expires_at 
        FROM verifications 
        WHERE LOWER(email) = LOWER($1) 
        ORDER BY id DESC LIMIT 1
    `, req.Email).Scan(&dbCode, &expiresAt)

	if err != nil {
		log.Printf("Verification code lookup failed for email %s: %v", req.Email, err)
		return &pb.VerifyCodeResponse{Success: false, Message: "Verification failed"}, nil
	}

	if dbCode != req.Code {
		log.Println("Incorrect code entered")
		return &pb.VerifyCodeResponse{Success: false, Message: "Incorrect code"}, nil
	}

	if time.Now().After(expiresAt) {
		log.Println("Code expired")
		return &pb.VerifyCodeResponse{Success: false, Message: "Code expired"}, nil
	}

	// ✅ Update user to verified
	_, err = s.db.Exec(ctx, `
        UPDATE users SET is_verified = true WHERE LOWER(email) = LOWER($1)
    `, req.Email)

	if err != nil {
		log.Printf("Failed to update user verified status for email %s: %v", req.Email, err)
		return &pb.VerifyCodeResponse{Success: false, Message: "Failed to activate account"}, nil
	}

	log.Printf("User verified successfully for email %s", req.Email)

	// ✅ Kirim email selamat datang
	go func() {
		err := s.emailSender.SendEmail(
			req.Email,
			"🎉 Welcome to AY.com!",
			"Hi there,\n\nYour account has been successfully verified and created.\n\nYou can now log in and start using all features.\n\n– AY.com Team",
		)
		if err != nil {
			log.Printf("❌ Failed to send welcome email: %v", err)
		} else {
			log.Printf("✅ Welcome email sent to %s", req.Email)
		}
	}()

	return &pb.VerifyCodeResponse{Success: true, Message: "Verification successful!"}, nil
}

func (s *server) ListAllUsers(ctx context.Context, _ *emptypb.Empty) (*pb.ListUsersResponse, error) {
	rows, err := s.db.Query(ctx, `
	SELECT id::text, name, email, username, is_banned, subscribe_newsletter
	FROM users
	`)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "DB error: %v", err)
	}
	defer rows.Close()

	var users []*pb.UserForAdmin

	for rows.Next() {
		var u pb.UserForAdmin
		err := rows.Scan(
			&u.Id,
			&u.Name,
			&u.Email,
			&u.Username,
			&u.IsBanned,
			&u.SubscribeNewsletter, // ✅ tambahkan ini
		)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "Row scan error: %v", err)
		}
		users = append(users, &u)
	}

	return &pb.ListUsersResponse{Users: users}, nil
}

func (s *server) ToggleUserBan(ctx context.Context, req *pb.ToggleUserBanRequest) (*pb.ToggleUserBanResponse, error) {
	_, err := s.db.Exec(ctx, `
		UPDATE users SET is_banned = $1 WHERE id = $2
	`, req.Banned, req.UserId)

	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to update user status: %v", err)
	}

	return &pb.ToggleUserBanResponse{
		Message: "User ban status updated successfully",
		Banned:  req.Banned,
	}, nil
}

func (s *server) SendVerificationCode(ctx context.Context, req *pb.SendVerificationCodeRequest) (*pb.SendVerificationCodeResponse, error) {
	verificationCode := utils.GenerateVerificationCode()

	// Simpan ke database
	_, err := s.db.Exec(ctx, `
        INSERT INTO verifications (email, code, expires_at)
        VALUES ($1, $2, NOW() + INTERVAL '5 minutes')
    `, req.Email, verificationCode)
	if err != nil {
		log.Println("Failed to insert verification code:", err)
		return nil, err
	}

	// Kirim email
	err = s.emailSender.SendVerificationCode(req.Email, verificationCode)
	if err != nil {
		log.Println("Failed to send verification email:", err)
		return nil, err
	}

	return &pb.SendVerificationCodeResponse{
		Message: "Verification code sent successfully!",
	}, nil
}
func (s *server) SubmitPremiumRequest(
	ctx context.Context,
	req *pb.PremiumRequestInput,
) (*pb.PremiumRequestResponse, error) {
	// 0) Cek apakah user sudah verified (premium)
	var isVerified bool
	err := s.db.QueryRow(ctx, `
        SELECT is_verified
          FROM users
         WHERE id = $1
    `, req.UserId).Scan(&isVerified)
	if err != nil {
		return nil, status.Errorf(
			codes.Internal,
			"Failed to check user verification: %v", err,
		)
	}
	if isVerified {
		return &pb.PremiumRequestResponse{
			Message: "Your account is already premium, cannot request again",
		}, nil
	}

	// 1) Cek apakah sudah ada pending
	var exists bool
	err = s.db.QueryRow(ctx, `
        SELECT EXISTS(
            SELECT 1 FROM premium_requests 
             WHERE user_id = $1 AND status = 'pending'
        )
    `, req.UserId).Scan(&exists)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "DB error: %v", err)
	}
	if exists {
		return &pb.PremiumRequestResponse{
			Message: "You already have a pending request",
		}, nil
	}

	// 2) Insert permintaan baru
	encryptedNIK, err := utils.Encrypt(req.NationalId)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to encrypt national ID: %v", err)
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO premium_requests (user_id, national_id, reason, photo_url)
		VALUES ($1, $2, $3, $4)
	`, req.UserId, encryptedNIK, req.Reason, req.PhotoUrl)

	if err != nil {
		return nil, status.Errorf(codes.Internal, "Insert failed: %v", err)
	}

	return &pb.PremiumRequestResponse{
		Message: "Request submitted successfully",
	}, nil
}

func (s *server) ListPremiumRequests(ctx context.Context, _ *emptypb.Empty) (*pb.PremiumRequestList, error) {
	rows, err := s.db.Query(ctx, `
        SELECT 
          r.id::text,       -- cast UUID ke text
          r.user_id,        -- integer
          u.name, u.email,
          r.national_id, r.reason, r.photo_url, r.status,
          TO_CHAR(r.created_at, 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
        FROM premium_requests r
        JOIN users u ON u.id = r.user_id
        ORDER BY r.created_at DESC
    `)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Query failed: %v", err)
	}
	defer rows.Close()

	var requests []*pb.PremiumRequest
	for rows.Next() {
		var r pb.PremiumRequest
		var statusStr string
		var encryptedNIK string

		if err := rows.Scan(
			&r.Id,
			&r.UserId,
			&r.UserName, &r.UserEmail,
			&encryptedNIK, &r.Reason, &r.PhotoUrl,
			&statusStr, &r.CreatedAt,
		); err != nil {
			return nil, status.Errorf(codes.Internal, "Scan error: %v", err)
		}

		// 🔐 Decrypt national ID
		decryptedNIK, err := utils.Decrypt(encryptedNIK)
		if err != nil {
			log.Printf("❌ Failed to decrypt NIK for request %s: %v", r.Id, err)
			decryptedNIK = "ERROR_DECRYPT"
		}
		r.NationalId = decryptedNIK

		// 🏷️ Mapping status
		switch statusStr {
		case "approved":
			r.Status = pb.PremiumStatus_APPROVED
		case "rejected":
			r.Status = pb.PremiumStatus_REJECTED
		default:
			r.Status = pb.PremiumStatus_PENDING
		}

		requests = append(requests, &r)
	}

	return &pb.PremiumRequestList{Requests: requests}, nil
}

func (s *server) UpdatePremiumRequestStatus(
	ctx context.Context,
	req *pb.UpdatePremiumStatusInput,
) (*pb.PremiumRequestResponse, error) {
	// 1) tentukan string status
	var statusStr string
	switch req.Status {
	case pb.PremiumStatus_APPROVED:
		statusStr = "approved"
	case pb.PremiumStatus_REJECTED:
		statusStr = "rejected"
	default:
		statusStr = "pending"
	}

	// 2) ambil user_id & email dalam satu query
	var userID int
	var userEmail string
	err := s.db.QueryRow(ctx, `
        SELECT r.user_id, u.email
          FROM premium_requests r
          JOIN users u ON u.id = r.user_id
         WHERE r.id = $1
    `, req.RequestId).Scan(&userID, &userEmail)
	if err != nil {
		return nil, status.Errorf(codes.Internal,
			"Lookup premium request failed: %v", err)
	}

	// 3) update tabel premium_requests
	if _, err := s.db.Exec(ctx, `
        UPDATE premium_requests
           SET status = $1
         WHERE id = $2
    `, statusStr, req.RequestId); err != nil {
		return nil, status.Errorf(codes.Internal,
			"Update premium_requests failed: %v", err)
	}

	// 4) jika approved, tandai user verified & kirim email
	if req.Status == pb.PremiumStatus_APPROVED {
		// set user verified
		if _, err := s.db.Exec(ctx, `
            UPDATE users SET is_verified = true WHERE id = $1
        `, userID); err != nil {
			log.Printf("Failed to set user verified: %v", err)
		}

		// kirim email notifikasi
		subject := "AY.com Premium Request Approved 🎉"
		body := fmt.Sprintf(
			"Hi,\n\nSelamat! Permintaan premium (ID: %s) Anda sudah *disetujui*.\n"+
				"Sekarang Anda dapat mengakses fitur eksklusif kami. Terima kasih telah bergabung!\n\n– Tim AY.com",
			req.RequestId,
		)
		if err := s.emailSender.SendEmail(userEmail, subject, body); err != nil {
			log.Printf("Failed to send approval email to %s: %v", userEmail, err)
		}
	}

	return &pb.PremiumRequestResponse{
		Message: "Status updated successfully",
	}, nil
}

func main() {
	loadConfig() // Panggil di awal main
	// Connect DB
	dbUrl := "postgres://ay_user:ay_password@postgres:5432/ay_auth_db"
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dbpool, err := pgxpool.New(ctx, dbUrl)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer dbpool.Close()

	err = dbpool.Ping(ctx)
	if err != nil {
		log.Fatalf("Unable to ping database: %v\n", err)
	}
	log.Println("Connected to PostgreSQL database successfully!")

	// Setup Email Sender
	emailSender := email.NewEmailSender(
		"smtp.gmail.com",
		587,
		"danielwidhiarto.binus@gmail.com",
		"qucz ybue dlzr iuuw",
		"AY.com",
	)

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterAuthServiceServer(grpcServer, &server{
		db:          dbpool,
		emailSender: emailSender,
	})

	log.Println("Auth Service gRPC server running on port 50051...")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
