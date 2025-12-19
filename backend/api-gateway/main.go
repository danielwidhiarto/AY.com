package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	_ "api-gateway/docs" // ← Removed: no such package, prevents compile error
	"api-gateway/internal/websocket"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger" // ← Tambahkan ini
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	pb "api-gateway/genproto/auth"
	categorypb "api-gateway/genproto/category"
	chatpb "api-gateway/genproto/chat"
	communitypb "api-gateway/genproto/community"
	threadpb "api-gateway/genproto/thread"
)

// @title AY.com API Gateway
// @version 1.0
// @description API Gateway untuk platform AY.com - Social Media Platform
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.ay.com/support
// @contact.email support@ay.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /
// @schemes http

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

var authService pb.AuthServiceClient
var chatClient chatpb.ChatServiceClient
var categoryClient categorypb.CategoryServiceClient
var hub = websocket.NewHub()
var communityClient communitypb.CommunityServiceClient
var threadClient threadpb.ThreadServiceClient

func SendNewsletterHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Subject string `json:"subject"`
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := authService.SendNewsletter(ctx, &pb.NewsletterRequest{
		Subject: req.Subject,
		Content: req.Content,
	})
	if err != nil {
		log.Println("❌ SendNewsletter gRPC error:", err)
		http.Error(w, "Failed to send newsletter", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": res.Message,
	})
}

func CaptchaHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := authService.GenerateCaptcha(ctx, &emptypb.Empty{})
	if err != nil {
		log.Println("❌ Failed to get captcha:", err)
		http.Error(w, "Failed to generate captcha", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"captcha_id":   res.CaptchaId,
		"image_base64": res.ImageBase64,
	})
}
func VerifyCaptchaHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CaptchaId string `json:"captcha_id"`
		Value     string `json:"value"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := authService.VerifyCaptcha(ctx, &pb.CaptchaVerifyRequest{
		CaptchaId: req.CaptchaId,
		Value:     req.Value,
	})
	if err != nil {
		log.Println("❌ Failed to verify captcha:", err)
		http.Error(w, "Captcha verification failed", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": res.Success,
		"message": res.Message,
	})
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, PATCH")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func CheckHarmfulMessageHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Message string `json:"message"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	payload := map[string]string{"message": req.Message}
	jsonData, _ := json.Marshal(payload)

	aiURL := "http://ai-service:5000/predict"
	resp, err := http.Post(aiURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Println("❌ Failed to connect to AI service:", err)
		http.Error(w, "AI service unavailable", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}

func ListAllUsersHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := authService.ListAllUsers(ctx, &emptypb.Empty{})
	if err != nil {
		log.Println("❌ Failed to list users:", err)
		http.Error(w, "Failed to list users", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(res.Users)
}
func ToggleUserBanHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]

	var req struct {
		Banned bool `json:"banned"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := authService.ToggleUserBan(ctx, &pb.ToggleUserBanRequest{
		UserId: userID,
		Banned: req.Banned,
	})

	if err != nil {
		log.Println("❌ ToggleUserBan gRPC error:", err)
		http.Error(w, "Failed to toggle ban", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": res.Message,
		"banned":  res.Banned,
	})
}

func CreateThreadHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID          int32   `json:"user_id"`
		Content         string  `json:"content"`
		ReplyPermission string  `json:"reply_permission"`
		ScheduledAt     *string `json:"scheduled_at"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := threadClient.CreateThread(ctx, &threadpb.CreateThreadRequest{
		UserId:          req.UserID,
		Content:         req.Content,
		ReplyPermission: req.ReplyPermission,
		ScheduledAt:     req.ScheduledAt,
		IsPosted:        req.ScheduledAt == nil, // if not scheduled, post now
	})
	if err != nil {
		log.Println("❌ Failed to create thread:", err)
		http.Error(w, "Failed to create thread", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(res)
}

func GetThreadByIdHandler(w http.ResponseWriter, r *http.Request) {
	idStr := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid thread ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := threadClient.GetThreadById(ctx, &threadpb.GetThreadRequest{Id: int32(id)})
	if err != nil {
		http.Error(w, "Thread not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(res)
}

// ListThreadsHandler – GET /api/threads
func ListThreadsHandler(w http.ResponseWriter, r *http.Request) {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	userIDStr := r.URL.Query().Get("user_id")
	userID, _ := strconv.Atoi(userIDStr)

	res, err := threadClient.ListUserThreads(ctx, &threadpb.UserRequest{UserId: int32(userID)})
	if err != nil {
		log.Println("❌ ListUserThreads error:", err)
		http.Error(w, "Failed to fetch threads", http.StatusInternalServerError)
		return
	}

	log.Printf("📨 API returning %d threads", len(res.Threads))
	json.NewEncoder(w).Encode(map[string]any{
		"threads": res.Threads,
	})
}

func ListNewsletterSubscribersHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := authService.ListAllUsers(ctx, &emptypb.Empty{})
	if err != nil {
		log.Println("❌ Failed to list users:", err)
		http.Error(w, "Failed to list users", http.StatusInternalServerError)
		return
	}

	// Filter hanya yang subscribe_newsletter = true
	type outUser struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Email    string `json:"email"`
		Username string `json:"username"`
	}

	var out []outUser
	for _, u := range res.Users {
		// Replace 'IsSubscribedToNewsletter' with the correct field name from UserForAdmin
		if u.SubscribeNewsletter {
			out = append(out, outUser{
				ID:       u.Id,
				Name:     u.Name,
				Email:    u.Email,
				Username: u.Username,
			})
		}
	}

	json.NewEncoder(w).Encode(out)
}

func InitiatePasswordResetHandler(w http.ResponseWriter, r *http.Request) {
	var reqBody struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if reqBody.Email == "" {
		http.Error(w, "Email cannot be empty", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	log.Printf("[API GATEWAY] 🔄 Calling authService.InitiatePasswordReset for email: %s", reqBody.Email)
	res, err := authService.InitiatePasswordReset(ctx, &pb.InitiatePasswordResetRequest{
		Email: reqBody.Email,
	})
	if err != nil {
		log.Printf("[API GATEWAY] ❌ InitiatePasswordReset gRPC error: %v", err)
		// Mengembalikan pesan error dari gRPC ke client jika ada
		http.Error(w, fmt.Sprintf("Failed to initiate password reset: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("[API GATEWAY] ✅ Successfully initiated password reset for email: %s", reqBody.Email)
	json.NewEncoder(w).Encode(map[string]string{
		"security_question": res.SecurityQuestion,
	})
}

// Handler untuk memverifikasi jawaban pertanyaan keamanan
func VerifySecurityAnswerHandler(w http.ResponseWriter, r *http.Request) {
	var reqBody struct {
		Email          string `json:"email"`
		SecurityAnswer string `json:"security_answer"`
	}
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if reqBody.Email == "" || reqBody.SecurityAnswer == "" {
		http.Error(w, "Email and security answer cannot be empty", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	log.Printf("[API GATEWAY] 🔄 Calling authService.VerifySecurityAnswer for email: %s", reqBody.Email)
	res, err := authService.VerifySecurityAnswer(ctx, &pb.VerifySecurityAnswerRequest{
		Email:          reqBody.Email,
		SecurityAnswer: reqBody.SecurityAnswer,
	})
	if err != nil {
		log.Printf("[API GATEWAY] ❌ VerifySecurityAnswer gRPC error: %v", err)
		http.Error(w, fmt.Sprintf("Failed to verify security answer: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("[API GATEWAY] ✅ Security answer verification result for %s: %t", reqBody.Email, res.Success)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": res.Success,
		"message": res.Message,
	})
}

// Handler untuk mereset password
func ResetPasswordHandler(w http.ResponseWriter, r *http.Request) {
	var reqBody struct {
		Email           string `json:"email"`
		NewPassword     string `json:"new_password"`
		ConfirmPassword string `json:"confirm_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if reqBody.Email == "" || reqBody.NewPassword == "" || reqBody.ConfirmPassword == "" {
		http.Error(w, "Email, new password, and confirm password cannot be empty", http.StatusBadRequest)
		return
	}
	// Validasi sederhana di gateway, validasi lebih detail ada di auth-service
	if reqBody.NewPassword != reqBody.ConfirmPassword {
		http.Error(w, "New passwords do not match", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	log.Printf("[API GATEWAY] 🔄 Calling authService.ResetPassword for email: %s", reqBody.Email)
	res, err := authService.ResetPassword(ctx, &pb.ResetPasswordRequest{
		Email:           reqBody.Email,
		NewPassword:     reqBody.NewPassword,
		ConfirmPassword: reqBody.ConfirmPassword, // auth-service juga akan memvalidasi ini
	})
	if err != nil {
		log.Printf("[API GATEWAY] ❌ ResetPassword gRPC error: %v", err)
		http.Error(w, fmt.Sprintf("Failed to reset password: %v", err), http.StatusInternalServerError)
		return
	}

	log.Printf("[API GATEWAY] ✅ Password reset result for %s: %t", reqBody.Email, res.Success)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": res.Success,
		"message": res.Message,
	})
}

func GoogleLoginHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("[API GATEWAY] GoogleLoginHandler: Received request")
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	var reqBody struct {
		IdToken string `json:"id_token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		log.Printf("[API GATEWAY] GoogleLoginHandler: Error decoding request body: %v", err)
		http.Error(w, "Invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	if reqBody.IdToken == "" {
		log.Println("[API GATEWAY] GoogleLoginHandler: Error - id_token is missing")
		http.Error(w, "id_token is required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second) // Timeout bisa disesuaikan
	defer cancel()

	log.Printf("[API GATEWAY] GoogleLoginHandler: Calling authService.LoginWithGoogle with ID token (first 30 chars): %s...", reqBody.IdToken[:min(30, len(reqBody.IdToken))])

	grpcResponse, err := authService.LoginWithGoogle(ctx, &pb.LoginWithGoogleRequest{
		IdToken: reqBody.IdToken,
	})

	if err != nil {
		log.Printf("❌ API Gateway: Raw error from authService.LoginWithGoogle gRPC call: %v", err)
		st, ok := status.FromError(err)
		if ok {
			log.Printf("[API GATEWAY] GoogleLoginHandler: gRPC error - Code: %s, Message: %s", st.Code(), st.Message())
			httpStatus := http.StatusInternalServerError
			switch st.Code() {
			case codes.InvalidArgument:
				httpStatus = http.StatusBadRequest
			case codes.Unauthenticated:
				httpStatus = http.StatusUnauthorized
			case codes.PermissionDenied:
				httpStatus = http.StatusForbidden
			case codes.NotFound: // Jika auth-service mengembalikan NotFound karena user tidak ada (sebelum auto-register)
				httpStatus = http.StatusNotFound
			case codes.AlreadyExists: // Jika terjadi konflik saat auto-register
				httpStatus = http.StatusConflict
			}
			http.Error(w, st.Message(), httpStatus)
		} else {
			log.Printf("[API GATEWAY] GoogleLoginHandler: Non-gRPC error: %s", err.Error())
			http.Error(w, "Failed to process Google login: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	log.Printf("[API GATEWAY] GoogleLoginHandler: Successfully processed Google login for email: %s", grpcResponse.User.GetEmail())

	// Mengembalikan respons yang sama formatnya dengan login biasa Anda
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"access_token":  grpcResponse.AccessToken,
		"refresh_token": grpcResponse.RefreshToken,
		"message":       grpcResponse.Message,
		"user":          grpcResponse.User, // pb.User akan di-marshal ke JSON dengan benar
	})
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func CreateCommunityHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string   `json:"name"`
		Description string   `json:"description"`
		LogoUrl     string   `json:"logo_url"`
		BannerUrl   string   `json:"banner_url"`
		Rules       string   `json:"rules"`
		Categories  []string `json:"categories"`
		CreatorId   int64    `json:"creator_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	resp, err := communityClient.CreateCommunity(r.Context(), &communitypb.CreateCommunityRequest{
		Name:        req.Name,
		Description: req.Description,
		LogoUrl:     req.LogoUrl,
		BannerUrl:   req.BannerUrl,
		Rules:       req.Rules,
		Categories:  req.Categories,
		CreatorId:   req.CreatorId,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(resp)
}
func ApproveCommunityHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	communityIDStr := vars["id"]
	communityID, err := strconv.ParseInt(communityIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid community ID", http.StatusBadRequest)
		return
	}

	_, err = communityClient.ApproveCommunity(r.Context(), &communitypb.ApproveCommunityRequest{
		CommunityId: communityID,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "community approved"})
}
func RejectCommunityHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	communityIDStr := vars["id"]
	communityID, err := strconv.ParseInt(communityIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid community ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	_, err = communityClient.RejectCommunity(r.Context(), &communitypb.RejectCommunityRequest{
		CommunityId: communityID,
		Reason:      req.Reason,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "community rejected"})
}
func GetCommunityDetailHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	communityID, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		http.Error(w, "invalid community ID", http.StatusBadRequest)
		return
	}

	resp, err := communityClient.GetCommunityDetail(r.Context(), &communitypb.CommunityId{Id: communityID})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(resp)
}
func GetAvailableCommunitiesHandler(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 25
	}

	resp, err := communityClient.GetAvailableCommunities(r.Context(), &communitypb.PaginationRequest{
		Page:     int32(page),
		PageSize: int32(pageSize),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(resp)
}
func GetUserCommunitiesHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return
	}

	resp, err := communityClient.GetUserCommunities(r.Context(), &communitypb.UserId{Id: userID})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(resp)
}
func GetPendingCommunitiesHandler(w http.ResponseWriter, r *http.Request) {
	resp, err := communityClient.GetPendingCommunities(r.Context(), &emptypb.Empty{})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(resp)
}
func SearchCommunitiesHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
	categories := r.URL.Query()["categories"]

	resp, err := communityClient.SearchCommunities(r.Context(), &communitypb.SearchRequest{
		Query:      query,
		Categories: categories,
		Page:       int32(page),
		PageSize:   int32(pageSize),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(resp)
}
func RequestToJoinCommunityHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	communityID, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		http.Error(w, "invalid community ID", http.StatusBadRequest)
		return
	}

	var req struct {
		UserId int64 `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	_, err = communityClient.RequestToJoinCommunity(r.Context(), &communitypb.JoinCommunityRequest{
		UserId:      req.UserId,
		CommunityId: communityID,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "join request sent"})
}
func GetJoinRequestsHandler(w http.ResponseWriter, r *http.Request) {
	communityID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		http.Error(w, "invalid community ID", http.StatusBadRequest)
		return
	}

	resp, err := communityClient.GetJoinRequests(r.Context(), &communitypb.CommunityId{Id: communityID})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(resp)
}
func AcceptJoinRequestHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	communityID, _ := strconv.ParseInt(vars["id"], 10, 64)
	userID, _ := strconv.ParseInt(vars["user_id"], 10, 64)

	_, err := communityClient.AcceptJoinRequest(r.Context(), &communitypb.JoinDecisionRequest{
		UserId:      userID,
		CommunityId: communityID,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "join request accepted"})
}
func RejectJoinRequestHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	communityID, _ := strconv.ParseInt(vars["id"], 10, 64)
	userID, _ := strconv.ParseInt(vars["user_id"], 10, 64)

	_, err := communityClient.RejectJoinRequest(r.Context(), &communitypb.JoinDecisionRequest{
		UserId:      userID,
		CommunityId: communityID,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "join request rejected"})
}
func PromoteToModeratorHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	communityID, _ := strconv.ParseInt(vars["id"], 10, 64)
	userID, _ := strconv.ParseInt(vars["user_id"], 10, 64)

	_, err := communityClient.PromoteToModerator(r.Context(), &communitypb.UserCommunityId{
		UserId:      userID,
		CommunityId: communityID,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "user promoted to moderator"})
}
func DemoteModeratorHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	communityID, _ := strconv.ParseInt(vars["id"], 10, 64)
	userID, _ := strconv.ParseInt(vars["user_id"], 10, 64)

	_, err := communityClient.DemoteModerator(r.Context(), &communitypb.UserCommunityId{
		UserId:      userID,
		CommunityId: communityID,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "user demoted from moderator"})
}
func GetCommunityMembersHandler(w http.ResponseWriter, r *http.Request) {
	communityID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		http.Error(w, "invalid community ID", http.StatusBadRequest)
		return
	}

	resp, err := communityClient.GetCommunityMembers(r.Context(), &communitypb.CommunityId{Id: communityID})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(resp)
}
func GetCategoriesHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := communityClient.GetCategories(ctx, &emptypb.Empty{})
	if err != nil {
		log.Println("❌ Failed to get community categories via community-service:", err)
		http.Error(w, "Failed to get categories", http.StatusInternalServerError)
		return
	}

	type outCategory struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}

	var result []outCategory
	for _, cat := range res.Categories {
		result = append(result, outCategory{
			ID:   cat.Id,
			Name: cat.Name,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func CreateCategoryHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	resp, err := communityClient.CreateCategory(r.Context(), &communitypb.CategoryRequest{Name: req.Name})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(resp)
}
func UpdateCategoryHandler(w http.ResponseWriter, r *http.Request) {
	categoryID, _ := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)

	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	_, err := communityClient.UpdateCategory(r.Context(), &communitypb.CategoryUpdateRequest{
		Id:   categoryID,
		Name: req.Name,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "category updated"})
}

// @Summary Delete Category
// @Description Delete a category by ID (admin only)
// @Tags Categories
// @Produce json
// @Security BearerAuth
// @Param id path string true "Category ID"
// @Success 200 {object} MessageResponse "Category deleted successfully"
// @Failure 400 {object} ErrorResponse "Invalid category ID"
// @Failure 401 {object} ErrorResponse "Authentication required"
// @Failure 403 {object} ErrorResponse "Admin access required"
// @Failure 404 {object} ErrorResponse "Category not found"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /api/categories/{id} [delete]
func DeleteCategoryHandler(w http.ResponseWriter, r *http.Request) {
	categoryID, _ := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)

	_, err := communityClient.DeleteCategory(r.Context(), &communitypb.CategoryId{Id: categoryID})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "category deleted"})
}

// [GET] /api/community/user/{id}/pending
func GetPendingCommunitiesForUserHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
	if err != nil {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return
	}

	// gRPC call ke community service
	resp, err := communityClient.GetPendingCommunitiesForUser(r.Context(), &communitypb.UserId{Id: userID})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(resp)
}

func DeleteConversationHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ChatID string `json:"chat_id"`
		UserID int32  `json:"user_id"`
	}

	// Decode JSON request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validasi input
	if req.ChatID == "" || req.UserID == 0 {
		http.Error(w, "chat_id and user_id are required", http.StatusBadRequest)
		return
	}

	// Buat context dengan timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Panggil gRPC ke ChatService
	res, err := chatClient.DeleteConversation(ctx, &chatpb.DeleteConversationRequest{
		ChatId: req.ChatID,
		UserId: req.UserID,
	})
	if err != nil {
		log.Println("❌ DeleteConversation gRPC error:", err)
		http.Error(w, "Failed to delete conversation", http.StatusInternalServerError)
		return
	}

	// Kirim respons ke client
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": res.Success,
		"message": res.Message,
	})
}
func BatchGetUsersByIdHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserIDs []int32 `json:"user_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.UserIDs) == 0 {
		http.Error(w, "user_ids is required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := authService.GetUsersById(ctx, &pb.GetUsersByIdRequest{
		UserIds: req.UserIDs,
	})
	if err != nil {
		log.Println("❌ BatchGetUsersById gRPC error:", err)
		http.Error(w, "Failed to get user details", http.StatusInternalServerError)
		return
	}

	var users []map[string]interface{}
	for _, u := range res.Users {
		users = append(users, map[string]interface{}{
			"id":             u.Id,
			"name":           u.Name,
			"username":       u.Username,
			"avatar":         u.ProfilePictureUrl,
			"follower_count": u.FollowerCount, // ← TAMBAHKAN INI!
		})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func AddPeopleToChatHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ChatID  string  `json:"chat_id"`
		UserIDs []int32 `json:"user_ids"`
	}

	// Decode JSON request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validasi input
	if req.ChatID == "" || len(req.UserIDs) == 0 {
		http.Error(w, "chat_id and user_ids are required", http.StatusBadRequest)
		return
	}

	// Buat context dengan timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Panggil gRPC ke ChatService
	res, err := chatClient.AddPeopleToChat(ctx, &chatpb.AddPeopleRequest{
		ChatId:  req.ChatID,
		UserIds: req.UserIDs,
	})
	if err != nil {
		log.Println("❌ AddPeopleToChat gRPC error:", err)
		http.Error(w, "Failed to add people to chat", http.StatusInternalServerError)
		return
	}

	// Kirim respons ke client
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": res.Success,
		"message": res.Message,
	})
	log.Printf("📥 Received AddPeopleToChat request: %+v", req)
}

func RemovePeopleFromChatHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ChatID  string  `json:"chat_id"`
		UserIDs []int32 `json:"user_ids"`
	}

	// Decode JSON request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validasi input
	if req.ChatID == "" || len(req.UserIDs) == 0 {
		http.Error(w, "chat_id and user_ids are required", http.StatusBadRequest)
		return
	}

	// Buat context dengan timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Panggil gRPC ke ChatService
	res, err := chatClient.RemovePeopleFromChat(ctx, &chatpb.RemovePeopleRequest{
		ChatId:  req.ChatID,
		UserIds: req.UserIDs,
	})
	if err != nil {
		log.Println("❌ RemovePeopleFromChat gRPC error:", err)
		http.Error(w, "Failed to remove people from chat", http.StatusInternalServerError)
		return
	}

	// Kirim respons ke client
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": res.Success,
		"message": res.Message,
	})
}

// ...existing code...

// ✅ TAMBAH 4 HANDLER UNTUK BLOCKING FEATURES DENGAN DEBUG
func BlockUserHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("🚫 [BlockUserHandler] Request received")

	// Read raw body first for debugging
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("❌ [BlockUserHandler] Error reading body: %v", err)
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	log.Printf("🔍 [BlockUserHandler] Raw request body: %s", string(body))

	// Reset body for JSON decoder
	r.Body = io.NopCloser(bytes.NewReader(body))

	var req struct {
		BlockerUserID int    `json:"blocker_user_id"`
		BlockedUserID int    `json:"blocked_user_id"`
		Reason        string `json:"reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("❌ [BlockUserHandler] JSON decode error: %v", err)
		log.Printf("❌ [BlockUserHandler] Failed to decode body: %s", string(body))
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("✅ [BlockUserHandler] Decoded request: %+v", req)
	log.Printf("🔍 [BlockUserHandler] Types - BlockerUserID: %T, BlockedUserID: %T", req.BlockerUserID, req.BlockedUserID)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	grpcReq := &pb.BlockUserRequest{
		BlockerUserId: strconv.Itoa(req.BlockerUserID),
		BlockedUserId: strconv.Itoa(req.BlockedUserID),
		Reason:        req.Reason,
	}
	log.Printf("🔍 [BlockUserHandler] gRPC request: %+v", grpcReq)

	res, err := authService.BlockUser(ctx, grpcReq)
	if err != nil {
		log.Printf("❌ [BlockUserHandler] gRPC error: %v", err)
		http.Error(w, "Failed to block user", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ [BlockUserHandler] Success: %+v", res)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": res.Success,
		"message": res.Message,
	})
}

func CheckBlockStatusHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("🔍 [CheckBlockStatusHandler] Request received")

	// Read raw body first for debugging
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("❌ [CheckBlockStatusHandler] Error reading body: %v", err)
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	log.Printf("🔍 [CheckBlockStatusHandler] Raw request body: %s", string(body))

	// Reset body for JSON decoder
	r.Body = io.NopCloser(bytes.NewReader(body))

	var req struct {
		UserID1 int `json:"user_id_1"`
		UserID2 int `json:"user_id_2"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("❌ [CheckBlockStatusHandler] JSON decode error: %v", err)
		log.Printf("❌ [CheckBlockStatusHandler] Failed to decode body: %s", string(body))
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("✅ [CheckBlockStatusHandler] Decoded request: %+v", req)
	log.Printf("🔍 [CheckBlockStatusHandler] Types - UserID1: %T, UserID2: %T", req.UserID1, req.UserID2)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	grpcReq := &pb.CheckBlockStatusRequest{
		UserId_1: strconv.Itoa(req.UserID1),
		UserId_2: strconv.Itoa(req.UserID2),
	}
	log.Printf("🔍 [CheckBlockStatusHandler] gRPC request: %+v", grpcReq)

	res, err := authService.CheckBlockStatus(ctx, grpcReq)
	if err != nil {
		log.Printf("❌ [CheckBlockStatusHandler] gRPC error: %v", err)
		http.Error(w, "Failed to check block status", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ [CheckBlockStatusHandler] Success: %+v", res)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"is_blocked":          res.IsBlocked,
		"user1_blocked_user2": res.User1BlockedUser2,
		"user2_blocked_user1": res.User2BlockedUser1,
	})
}

func UnblockUserHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("🔓 [UnblockUserHandler] Request received")

	// Read raw body first for debugging
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("❌ [UnblockUserHandler] Error reading body: %v", err)
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	log.Printf("🔍 [UnblockUserHandler] Raw request body: %s", string(body))

	// Reset body for JSON decoder
	r.Body = io.NopCloser(bytes.NewReader(body))

	var req struct {
		BlockerUserID int `json:"blocker_user_id"`
		BlockedUserID int `json:"blocked_user_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("❌ [UnblockUserHandler] JSON decode error: %v", err)
		log.Printf("❌ [UnblockUserHandler] Failed to decode body: %s", string(body))
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("✅ [UnblockUserHandler] Decoded request: %+v", req)
	log.Printf("🔍 [UnblockUserHandler] Types - BlockerUserID: %T, BlockedUserID: %T", req.BlockerUserID, req.BlockedUserID)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	grpcReq := &pb.UnblockUserRequest{
		BlockerUserId: strconv.Itoa(req.BlockerUserID),
		BlockedUserId: strconv.Itoa(req.BlockedUserID),
	}
	log.Printf("🔍 [UnblockUserHandler] gRPC request: %+v", grpcReq)

	res, err := authService.UnblockUser(ctx, grpcReq)
	if err != nil {
		log.Printf("❌ [UnblockUserHandler] gRPC error: %v", err)
		http.Error(w, "Failed to unblock user", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ [UnblockUserHandler] Success: %+v", res)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": res.Success,
		"message": res.Message,
	})
}

func GetBlockedUsersHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("📋 [GetBlockedUsersHandler] Request received")

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		log.Println("❌ [GetBlockedUsersHandler] Missing user_id parameter")
		http.Error(w, "Missing user_id parameter", http.StatusBadRequest)
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	log.Printf("🔍 [GetBlockedUsersHandler] Query params - userID: %s, page: %d, limit: %d", userID, page, limit)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	grpcReq := &pb.GetBlockedUsersRequest{
		UserId: userID,
		Page:   int32(page),
		Limit:  int32(limit),
	}
	log.Printf("🔍 [GetBlockedUsersHandler] gRPC request: %+v", grpcReq)

	res, err := authService.GetBlockedUsers(ctx, grpcReq)
	if err != nil {
		log.Printf("❌ [GetBlockedUsersHandler] gRPC error: %v", err)
		http.Error(w, "Failed to get blocked users", http.StatusInternalServerError)
		return
	}

	log.Printf("✅ [GetBlockedUsersHandler] Success: %d blocked users", len(res.BlockedUsers))
	json.NewEncoder(w).Encode(map[string]interface{}{
		"blocked_users": res.BlockedUsers,
		"total_count":   res.TotalCount,
		"success":       res.Success,
		"message":       res.Message,
	})
}

// ...existing code...

func SearchMessagesHandler(w http.ResponseWriter, r *http.Request) {
	// Ambil parameter dari query string
	chatID := r.URL.Query().Get("chat_id")
	query := r.URL.Query().Get("q")
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	if chatID == "" || query == "" {
		http.Error(w, "chat_id and q (query) are required", http.StatusBadRequest)
		return
	}

	// Parse page dan limit
	page := int32(1)
	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = int32(p)
		}
	}

	limit := int32(20)
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = int32(l)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Panggil gRPC ke ChatService
	res, err := chatClient.SearchMessages(ctx, &chatpb.SearchMessagesRequest{
		ChatId: chatID,
		Query:  query,
		Page:   page,
		Limit:  limit,
	})

	if err != nil {
		log.Println("❌ SearchMessages gRPC error:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

// Di main() function, pastikan routes sudah benar:
func main() {
	go hub.Run()
	go websocket.StartRabbitListener(hub)

	connThread, err := grpc.Dial("thread-service:50054", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Failed to connect to ThreadService: %v", err)
	}
	defer connThread.Close()
	threadClient = threadpb.NewThreadServiceClient(connThread)

	connCommunity, err := grpc.Dial("community-service:50055", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Failed to connect to community-service: %v", err)
	}
	defer connCommunity.Close()

	communityClient = communitypb.NewCommunityServiceClient(connCommunity)

	// Koneksi ke AuthService
	conn, err := grpc.Dial("auth-service:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Failed to connect to AuthService: %v", err)
	}
	defer conn.Close()

	connChat, err := grpc.Dial("chat-service:50052", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Failed to connect to ChatService: %v", err)
	}
	defer connChat.Close()

	chatClient = chatpb.NewChatServiceClient(connChat)

	authService = pb.NewAuthServiceClient(conn)

	connCategory, err := grpc.Dial("category-service:50053", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("Failed to connect to CategoryService: %v", err)
	}
	defer connCategory.Close()
	categoryClient = categorypb.NewCategoryServiceClient(connCategory)

	r := mux.NewRouter()

	// ✅ Tambahkan route untuk Swagger UI
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	r.HandleFunc("/register", RegisterHandler).Methods("POST")
	r.HandleFunc("/verify-code", VerifyCodeHandler).Methods("POST")
	r.HandleFunc("/send-verification-code", SendVerificationCodeHandler).Methods("POST")
	r.HandleFunc("/forgot-password/initiate", InitiatePasswordResetHandler).Methods("POST")
	r.HandleFunc("/forgot-password/verify-answer", VerifySecurityAnswerHandler).Methods("POST")
	r.HandleFunc("/forgot-password/reset", ResetPasswordHandler).Methods("POST")
	r.HandleFunc("/login", LoginHandler).Methods("POST")
	r.HandleFunc("/auth/google/login", GoogleLoginHandler).Methods("POST")
	r.HandleFunc("/captcha", CaptchaHandler).Methods("GET")
	r.HandleFunc("/verify-captcha", VerifyCaptchaHandler).Methods("POST")
	r.HandleFunc("/me", GetMyProfileHandler).Methods("GET")
	r.HandleFunc("/update-profile", UpdateProfileHandler).Methods("PATCH")
	r.HandleFunc("/api/users", SearchUsersHandler).Methods("GET")

	r.HandleFunc("/api/search/people", SearchUsersHandler).Methods("GET") // 👈 tambahkan ini
	r.HandleFunc("/api/conversations", CreateChatHandler).Methods("POST")
	r.HandleFunc("/api/conversations", ListConversationsHandler).Methods("GET")
	r.HandleFunc("/api/conversations", DeleteConversationHandler).Methods("DELETE")
	r.HandleFunc("/api/conversations/add-people", AddPeopleToChatHandler).Methods("POST")
	r.HandleFunc("/api/conversations/remove-people", RemovePeopleFromChatHandler).Methods("POST")
	r.HandleFunc("/api/chat/search", SearchMessagesHandler).Methods("GET")

	r.HandleFunc("/api/messages", SendMessageHandler).Methods("POST")
	r.HandleFunc("/api/messages", GetMessagesHandler).Methods("GET")
	r.HandleFunc("/api/messages/{id}", UnsendMessageHandler).Methods("DELETE")
	r.HandleFunc("/api/users/{username}", GetUserByUsernameHandler).Methods("GET")
	r.HandleFunc("/api/follow", FollowUserHandler).Methods("POST")
	r.HandleFunc("/api/unfollow", UnfollowUserHandler).Methods("POST")
	r.HandleFunc("/api/check-follow", CheckFollowHandler).Methods("GET")
	r.HandleFunc("/api/users/{username}/follow-count", CountFollowersHandler).Methods("GET")
	r.HandleFunc("/api/users/batch", BatchGetUsersByIdHandler).Methods("POST")

	r.HandleFunc("/api/community", CreateCommunityHandler).Methods("POST")
	r.HandleFunc("/api/community/{id}/approve", ApproveCommunityHandler).Methods("POST")
	r.HandleFunc("/api/community/{id}/reject", RejectCommunityHandler).Methods("POST")
	r.HandleFunc("/api/community/{id}", GetCommunityDetailHandler).Methods("GET")
	r.HandleFunc("/api/communities", GetAvailableCommunitiesHandler).Methods("GET")
	r.HandleFunc("/api/community/user/{id}", GetUserCommunitiesHandler).Methods("GET")
	r.HandleFunc("/api/community/pending", GetPendingCommunitiesHandler).Methods("GET")
	r.HandleFunc("/api/community/search", SearchCommunitiesHandler).Methods("GET")

	r.HandleFunc("/api/community/{id}/join", RequestToJoinCommunityHandler).Methods("POST")
	r.HandleFunc("/api/community/{id}/requests", GetJoinRequestsHandler).Methods("GET")
	r.HandleFunc("/api/community/{id}/requests/{user_id}/accept", AcceptJoinRequestHandler).Methods("POST")
	r.HandleFunc("/api/community/{id}/requests/{user_id}/reject", RejectJoinRequestHandler).Methods("POST")
	r.HandleFunc("/api/community/{id}/promote/{user_id}", PromoteToModeratorHandler).Methods("POST")
	r.HandleFunc("/api/community/{id}/demote/{user_id}", DemoteModeratorHandler).Methods("POST")
	r.HandleFunc("/api/community/{id}/members", GetCommunityMembersHandler).Methods("GET")

	r.HandleFunc("/api/community/user/{id}/pending", GetPendingCommunitiesForUserHandler).Methods("GET")

	r.HandleFunc("/api/categories", GetCategoriesHandler).Methods("GET")
	r.HandleFunc("/api/categories", CreateCategoryHandler).Methods("POST")
	r.HandleFunc("/api/categories/{id}", UpdateCategoryHandler).Methods("PUT")
	r.HandleFunc("/api/categories/{id}", DeleteCategoryHandler).Methods("DELETE")

	r.HandleFunc("/admin/pending-communities", GetPendingCommunitiesHandler).Methods("GET")
	r.HandleFunc("/admin/community/{id}/approve", ApproveCommunityHandler).Methods("POST")
	r.HandleFunc("/admin/community/{id}/reject", RejectCommunityHandler).Methods("POST")

	r.HandleFunc("/api/threads", CreateThreadHandler).Methods("POST")
	r.HandleFunc("/api/threads/{id}", GetThreadByIdHandler).Methods("GET")
	r.HandleFunc("/api/threads", ListThreadsHandler).Methods("GET")

	r.HandleFunc("/admin/premium-requests/{id}/status", UpdatePremiumRequestStatusHandler).Methods("PATCH")
	r.HandleFunc("/premium-request", SubmitPremiumRequestHandler).Methods("POST")
	r.HandleFunc("/admin/premium-requests", ListPremiumRequestsHandler).Methods("GET") // kalau dibutuhkan admin

	r.HandleFunc("/api/report-user", SubmitUserReportHandler).Methods("POST")
	r.HandleFunc("/admin/user-reports", ListUserReportsHandler).Methods("GET")
	r.HandleFunc("/admin/user-reports/{id}/status", UpdateUserReportStatusHandler).Methods("PATCH")

	r.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		websocket.ServeWs(hub, w, r)
	})
	r.HandleFunc("/ai/sentiment", CheckHarmfulMessageHandler).Methods("POST")

	r.HandleFunc("/admin/users", ListAllUsersHandler).Methods("GET")
	r.HandleFunc("/admin/users/{id}/ban", ToggleUserBanHandler).Methods("PATCH")

	r.HandleFunc("/admin/thread-categories", ListThreadCategoriesHandler).Methods("GET")
	r.HandleFunc("/admin/thread-categories", CreateThreadCategoryHandler).Methods("POST")
	r.HandleFunc("/admin/thread-categories/{id}", UpdateThreadCategoryHandler).Methods("PUT")
	r.HandleFunc("/admin/thread-categories/{id}", DeleteThreadCategoryHandler).Methods("DELETE")
	r.HandleFunc("/admin/newsletter", SendNewsletterHandler).Methods("POST")
	r.HandleFunc("/admin/newsletter/subscribers", ListNewsletterSubscribersHandler).Methods("GET")

	r.HandleFunc("/admin/community-categories", ListCommunityCategoriesHandler).Methods("GET")
	r.HandleFunc("/admin/community-categories", CreateCommunityCategoryHandler).Methods("POST")
	r.HandleFunc("/admin/community-categories/{id}", UpdateCommunityCategoryHandler).Methods("PUT")
	r.HandleFunc("/admin/community-categories/{id}", DeleteCommunityCategoryHandler).Methods("DELETE")

	// ✅ TAMBAH ROUTES DENGAN LOGGING
	r.HandleFunc("/api/auth/block-user", func(w http.ResponseWriter, r *http.Request) {
		log.Println("🔍 [ROUTER] /api/auth/block-user hit")
		BlockUserHandler(w, r)
	}).Methods("POST")

	r.HandleFunc("/api/auth/unblock-user", func(w http.ResponseWriter, r *http.Request) {
		log.Println("🔍 [ROUTER] /api/auth/unblock-user hit")
		UnblockUserHandler(w, r)
	}).Methods("POST")

	r.HandleFunc("/api/auth/blocked-users", func(w http.ResponseWriter, r *http.Request) {
		log.Println("🔍 [ROUTER] /api/auth/blocked-users hit")
		GetBlockedUsersHandler(w, r)
	}).Methods("GET")

	r.HandleFunc("/api/auth/check-block-status", func(w http.ResponseWriter, r *http.Request) {
		log.Println("🔍 [ROUTER] /api/auth/check-block-status hit")
		CheckBlockStatusHandler(w, r)
	}).Methods("POST")

	log.Println("API Gateway running on port 8080...")
	log.Println("📚 Swagger documentation available at: http://localhost:8080/swagger/index.html")
	http.ListenAndServe(":8080", enableCORS(r))
}

func SubmitUserReportHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ReporterUserID int32  `json:"reporter_user_id"` // ✅ snake_case tag
		ReportedUserID int32  `json:"reported_user_id"` // ✅ snake_case tag
		Reason         string `json:"reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := authService.SubmitUserReport(ctx, &pb.SubmitUserReportRequest{
		ReporterUserId: body.ReporterUserID,
		ReportedUserId: body.ReportedUserID,
		Reason:         body.Reason,
	})
	if err != nil {
		http.Error(w, "Failed to submit report", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Report submitted",
	})

	log.Printf("📩 Report received: %+v\n", body)
}

func ListUserReportsHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := authService.ListUserReports(ctx, &emptypb.Empty{})
	if err != nil {
		log.Println("❌ ListUserReports gRPC error:", err)
		http.Error(w, "Failed to fetch reports", http.StatusInternalServerError)
		return
	}

	if res == nil || res.Reports == nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]any{})
		return
	}

	// Ubah enum status jadi string literal biar cocok sama frontend
	type outReport struct {
		ID               string `json:"id"`
		ReporterUserID   int32  `json:"reporter_user_id"`
		ReporterUsername string `json:"reporter_username"`
		ReportedUserID   int32  `json:"reported_user_id"`
		ReportedUsername string `json:"reported_username"`
		Reason           string `json:"reason"`
		Status           string `json:"status"` // ← ini sebagai string
		CreatedAt        string `json:"created_at"`
	}

	var out []outReport
	for _, r := range res.Reports {
		out = append(out, outReport{
			ID:               r.Id,
			ReporterUserID:   r.ReporterUserId,
			ReporterUsername: r.ReporterUsername,
			ReportedUserID:   r.ReportedUserId,
			ReportedUsername: r.ReportedUsername,
			Reason:           r.Reason,
			Status:           r.Status.String(), // enum → string: REPORT_PENDING dst
			CreatedAt:        r.CreatedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func UpdateUserReportStatusHandler(w http.ResponseWriter, r *http.Request) {
	reportID := mux.Vars(r)["id"]

	var body struct {
		Status string `json:"status"` // "REPORT_APPROVED" or "REPORT_REJECTED"
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	var status pb.ReportStatus
	switch body.Status {
	case "REPORT_APPROVED":
		status = pb.ReportStatus_REPORT_APPROVED
	case "REPORT_REJECTED":
		status = pb.ReportStatus_REPORT_REJECTED
	default:
		http.Error(w, "Invalid status", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := authService.UpdateUserReportStatus(ctx, &pb.UpdateUserReportStatusRequest{
		ReportId: reportID,
		Status:   status,
	})
	if err != nil {
		http.Error(w, "Failed to update report status", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Status updated",
	})
}

func CountFollowersHandler(w http.ResponseWriter, r *http.Request) {
	username := mux.Vars(r)["username"]

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	userRes, err := authService.GetUserByUsername(ctx, &pb.GetUserRequest{
		Username: username,
	})
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	countRes, err := authService.CountFollowers(ctx, &pb.CountFollowersRequest{
		UserId: int32(atoiOrZero(userRes.Id)),
	})
	if err != nil {
		http.Error(w, "Failed to count followers", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]int32{
		"followers": countRes.FollowerCount,
		"following": countRes.FollowingCount,
	})
}

func CheckFollowHandler(w http.ResponseWriter, r *http.Request) {
	followerIDStr := r.URL.Query().Get("follower_id")
	followingUsername := r.URL.Query().Get("following_username")

	if followerIDStr == "" || followingUsername == "" {
		http.Error(w, "Missing query parameters", http.StatusBadRequest)
		return
	}

	followerID, err := strconv.Atoi(followerIDStr)
	if err != nil {
		http.Error(w, "Invalid follower_id", http.StatusBadRequest)
		return
	}

	// ambil ID user yang di-follow berdasarkan username
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	userRes, err := authService.GetUserByUsername(ctx, &pb.GetUserRequest{
		Username: followingUsername,
	})
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	checkRes, err := authService.CheckFollow(ctx, &pb.CheckFollowRequest{
		FollowerId:  int32(followerID),
		FollowingId: int32(atoiOrZero(userRes.Id)),
	})
	if err != nil {
		http.Error(w, "Failed to check follow", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]bool{
		"is_following": checkRes.IsFollowing,
	})
}

func atoiOrZero(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}

func GetUserByUsernameHandler(w http.ResponseWriter, r *http.Request) {
	username := mux.Vars(r)["username"]

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := authService.GetUserByUsername(ctx, &pb.GetUserRequest{Username: username})
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(res)
}

func FollowUserHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		FollowerID  int32 `json:"follower_id"`
		FollowingID int32 `json:"following_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	res, err := authService.FollowUser(ctx, &pb.FollowRequest{
		FollowerId:  body.FollowerID,
		FollowingId: body.FollowingID,
	})
	if err != nil {
		http.Error(w, "Failed to follow", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": res.Message,
	})
}

func UnfollowUserHandler(w http.ResponseWriter, r *http.Request) {
	var body struct {
		FollowerID  int32 `json:"follower_id"`
		FollowingID int32 `json:"following_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	res, err := authService.UnfollowUser(ctx, &pb.UnfollowRequest{
		FollowerId:  body.FollowerID,
		FollowingId: body.FollowingID,
	})
	if err != nil {
		http.Error(w, "Failed to unfollow", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": res.Message,
	})
}

func SubmitPremiumRequestHandler(w http.ResponseWriter, r *http.Request) {
	// 1) Parse body termasuk user_id
	var body struct {
		UserID     int32  `json:"user_id"`
		NationalID string `json:"national_id"`
		Reason     string `json:"reason"`
		PhotoURL   string `json:"photo_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	// 2) Buat context tanpa metadata auth
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 3) Panggil gRPC SubmitPremiumRequest langsung
	_, err := authService.SubmitPremiumRequest(ctx, &pb.PremiumRequestInput{
		UserId:     body.UserID,
		NationalId: body.NationalID,
		Reason:     body.Reason,
		PhotoUrl:   body.PhotoURL,
	})
	if err != nil {
		log.Println("❌ SubmitPremiumRequest error:", err)
		http.Error(w, "Failed to submit request", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Premium request submitted",
	})
}

func ListPremiumRequestsHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	res, err := authService.ListPremiumRequests(ctx, &emptypb.Empty{})
	if err != nil {
		http.Error(w, fmt.Sprintf("Error: %v", err), http.StatusInternalServerError)
		return
	}

	// THIS: json.NewEncoder(w).Encode(res.Requests)
	// → instead, map into a DTO that emits status as a string
	type outReq struct {
		ID         string `json:"id"`
		UserID     int32  `json:"user_id"`
		UserName   string `json:"user_name"`
		UserEmail  string `json:"user_email"`
		NationalID string `json:"national_id"`
		Reason     string `json:"reason"`
		PhotoURL   string `json:"photo_url"`
		Status     string `json:"status"`
		CreatedAt  string `json:"created_at"`
	}

	outs := make([]outReq, 0, len(res.Requests))
	for _, pr := range res.Requests {
		outs = append(outs, outReq{
			ID:         pr.Id,
			UserID:     pr.UserId,
			UserName:   pr.UserName,
			UserEmail:  pr.UserEmail,
			NationalID: pr.NationalId,
			Reason:     pr.Reason,
			PhotoURL:   pr.PhotoUrl,
			Status:     pr.Status.String(), // <— always "PENDING"/"APPROVED"/"REJECTED"
			CreatedAt:  pr.CreatedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(outs)
}

func UpdatePremiumRequestStatusHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"] // string
	var req struct{ Status string }
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	var status pb.PremiumStatus
	switch req.Status {
	case "APPROVED":
		status = pb.PremiumStatus_APPROVED
	case "REJECTED":
		status = pb.PremiumStatus_REJECTED
	default:
		http.Error(w, "Invalid status", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	_, err := authService.UpdatePremiumRequestStatus(ctx, &pb.UpdatePremiumStatusInput{
		RequestId: id, // UUID string
		Status:    status,
	})
	if err != nil {
		log.Println("❌ UpdatePremiumRequestStatus error:", err)
		http.Error(w, "Failed to update", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "Status updated"})
}

func ListCommunityCategoriesHandler(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	res, err := categoryClient.ListCommunityCategories(ctx, &emptypb.Empty{})
	if err != nil {
		log.Printf("❌ gRPC error: %v", err)
		http.Error(w, "Failed to fetch categories", http.StatusInternalServerError)
		return
	}

	var categories []map[string]interface{}
	for _, cat := range res.Categories {
		categories = append(categories, map[string]interface{}{
			"id":          cat.Id,
			"name":        cat.Name,
			"description": cat.Description,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categories)
}

func CreateCommunityCategoryHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := categoryClient.CreateCommunityCategory(ctx, &categorypb.CategoryInput{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		http.Error(w, "Failed to create category", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(res)
}
func UpdateCommunityCategoryHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := categoryClient.UpdateCommunityCategory(ctx, &categorypb.UpdateCategoryInput{
		Id:          id,
		Name:        req.Name,
		Description: req.Description,
	})

	if err != nil {
		log.Println("❌ Failed to update community category:", err)
		http.Error(w, "Failed to update category", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(res)
}

func DeleteCommunityCategoryHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := categoryClient.DeleteCommunityCategory(ctx, &categorypb.CategoryId{Id: id})
	if err != nil {
		log.Println("❌ Failed to delete community category:", err)
		http.Error(w, "Failed to delete category", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(res)
}

func ListThreadCategoriesHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := categoryClient.ListThreadCategories(ctx, &emptypb.Empty{})
	if err != nil {
		http.Error(w, "Failed to fetch thread categories", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(res.Categories)
}

func CreateThreadCategoryHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := categoryClient.CreateThreadCategory(ctx, &categorypb.CategoryInput{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		http.Error(w, "Failed to create category", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(res)
}

func UpdateThreadCategoryHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := categoryClient.UpdateThreadCategory(ctx, &categorypb.UpdateCategoryInput{
		Id:          id,
		Name:        req.Name,
		Description: req.Description,
	})

	if err != nil {
		log.Println("❌ Failed to update thread category:", err)
		http.Error(w, "Failed to update category", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(res)
}

func DeleteThreadCategoryHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := categoryClient.DeleteThreadCategory(ctx, &categorypb.CategoryId{Id: id})
	if err != nil {
		http.Error(w, "Failed to delete category", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(res)
}

// ListConversationsHandler – GET /api/conversations?user_id=42
func ListConversationsHandler(w http.ResponseWriter, r *http.Request) {
	uidStr := r.URL.Query().Get("user_id")
	if uidStr == "" {
		http.Error(w, "Missing user_id", http.StatusBadRequest)
		return
	}
	uid, err := strconv.Atoi(uidStr)
	if err != nil {
		http.Error(w, "Invalid user_id", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := chatClient.ListConversations(ctx, &chatpb.ListConversationsRequest{
		UserId: int32(uid),
	})
	if err != nil {
		log.Println("❌ ListConversations gRPC error:", err)
		http.Error(w, "Failed to list conversations", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(res.Conversations)
}

func UnsendMessageHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	messageID := vars["id"]
	if messageID == "" {
		http.Error(w, "Missing message ID", http.StatusBadRequest)
		return
	}

	var req struct {
		SenderID string `json:"sender_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// 🔧 Konversi ke int32
	senderIDInt, err := strconv.Atoi(req.SenderID)
	if err != nil {
		http.Error(w, "Invalid sender_id", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := chatClient.UnsendMessage(ctx, &chatpb.UnsendMessageRequest{
		MessageId: messageID,
		SenderId:  int32(senderIDInt),
	})
	if err != nil {
		log.Println("❌ UnsendMessage gRPC error:", err)

		http.Error(w, "Failed to unsend message", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": res.Success,
		"message": res.Message,
	})
}

func GetMessagesHandler(w http.ResponseWriter, r *http.Request) {
	chatID := r.URL.Query().Get("chat_id")
	if chatID == "" {
		http.Error(w, "Missing chat_id", http.StatusBadRequest)
		return
	}

	// Ambil pagination (default: page=1, limit=20)
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	page := 1
	limit := 20

	if p, err := strconv.Atoi(pageStr); err == nil {
		page = p
	}
	if l, err := strconv.Atoi(limitStr); err == nil {
		limit = l
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := chatClient.GetMessages(ctx, &chatpb.GetMessagesRequest{
		ChatId: chatID,
		Page:   int32(page),
		Limit:  int32(limit),
	})
	if err != nil {
		log.Println("❌ GetMessages gRPC error:", err)
		http.Error(w, "Failed to fetch messages", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(res)
}

func SendMessageHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SenderID int32  `json:"sender_id"`
		ChatID   string `json:"chat_id"`
		Content  string `json:"content"`
		Type     string `json:"type"`
		Media    []struct {
			Url  string `json:"url"`
			Type string `json:"type"`
		} `json:"media"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	var mediaPtrs []*chatpb.Media
	for _, m := range req.Media {
		mediaPtrs = append(mediaPtrs, &chatpb.Media{
			Url:  m.Url,
			Type: m.Type,
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := chatClient.SendMessage(ctx, &chatpb.SendMessageRequest{
		SenderId: req.SenderID,
		ChatId:   req.ChatID,
		Content:  req.Content,
		Type:     req.Type,
		Media:    mediaPtrs,
	})

	if err != nil {
		log.Println("❌ SendMessage gRPC error:", err)
		http.Error(w, "Failed to send message", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message_id": res.MessageId,
		"sent_at":    res.SentAt,
	})
}
func CreateChatHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserIDs []int32 `json:"user_ids"` // ← harus int32, bukan string
		Name    string  `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := chatClient.CreateChat(ctx, &chatpb.CreateChatRequest{
		UserIds: req.UserIDs, // ← int32[]
		Name:    req.Name,
	})
	if err != nil {
		log.Println("❌ CreateChat gRPC error:", err)
		http.Error(w, "Failed to create chat", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"chat_id": res.ChatId,
	})
}

func SearchUsersHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("search")
	if query == "" {
		http.Error(w, "Missing search query", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	res, err := authService.SearchUsers(ctx, &pb.SearchUsersRequest{Query: query})
	if err != nil {
		http.Error(w, "Failed to search users", http.StatusInternalServerError)
		return
	}

	var result []map[string]string
	for _, u := range res.Users {
		result = append(result, map[string]string{
			"id":       u.Id,
			"name":     u.Name,
			"username": u.Username,
			"avatar":   u.ProfilePictureUrl,
		})
	}

	json.NewEncoder(w).Encode(result)
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// @Summary Update User Profile
// @Description Update profile information for current user
// @Tags User Profile
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param name formData string false "Full name"
// @Param username formData string false "Username (must be unique)"
// @Param email formData string false "Email address"
// @Param password formData string false "New password"
// @Param current_password formData string false "Current password (required when changing password)"
// @Param gender formData string false "Gender (male/female/other)"
// @Param date_of_birth formData string false "Date of birth (YYYY-MM-DD format)"
// @Param bio formData string false "User biography"
// @Param profile_picture_url formData string false "Profile picture URL"
// @Param banner_url formData string false "Profile banner URL"
// @Param is_private formData boolean false "Set account as private"
// @Param subscribe_newsletter formData boolean false "Subscribe to newsletter"
// @Success 200 {object} UpdateProfileResponse "Profile updated successfully"
// @Failure 400 {object} ErrorResponse "Invalid request data"
// @Failure 401 {object} ErrorResponse "Authentication required"
// @Failure 409 {object} ErrorResponse "Username or email already exists"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /update-profile [patch]
func UpdateProfileHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("[API GATEWAY] UpdateProfileHandler: Received PATCH request") // 1. Log awal handler

	token := r.Header.Get("Authorization")
	log.Printf("[API GATEWAY] UpdateProfileHandler: Authorization token present: %t", token != "") // 2. Log keberadaan token
	if token == "" {
		log.Println("[API GATEWAY] UpdateProfileHandler: Error - Missing Authorization token")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	err := r.ParseMultipartForm(10 << 20) // 10 MB
	if err != nil {
		log.Printf("[API GATEWAY] UpdateProfileHandler: Error parsing multipart form: %v", err) // 3. Log error parsing form
		http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}
	log.Println("[API GATEWAY] UpdateProfileHandler: Successfully parsed multipart form")

	form := r.MultipartForm
	get := func(key string) string {
		if v, ok := form.Value[key]; ok && len(v) > 0 {
			return v[0]
		}
		return ""
	}
	strToOptPtr := func(s string) *string {
		if s == "" {
			return nil
		}
		return &s
	}
	getBool := func(key string) bool {
		val := get(key)
		return val == "true" || val == "1"
	}

	// ✅ ADD LOGGING FOR is_private
	log.Printf("[API GATEWAY] Extracted form data: name='%s', username='%s', email='%s', password_provided='%t', current_password_provided='%t', gender='%s', dob='%s', bio_len=%d, profile_url='%s', banner_url='%s', subscribe='%s', is_private='%s'",
		get("name"),
		get("username"),
		get("email"),
		get("password") != "",
		get("current_password") != "",
		get("gender"),
		get("date_of_birth"),
		len(get("bio")),
		get("profile_picture_url"),
		get("banner_url"),
		get("subscribe_newsletter"),
		get("is_private"), // ✅ ADD THIS
	)

	profilePicURL := get("profile_picture_url")
	bannerURL := get("banner_url")

	// Membuat context dengan metadata untuk gRPC call
	ctxWithToken := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", token))
	ctx, cancel := context.WithTimeout(ctxWithToken, 10*time.Second)
	defer cancel()

	updateReq := &pb.UpdateProfileRequest{
		Name:                get("name"),
		Username:            get("username"),
		Email:               get("email"),
		Password:            strToOptPtr(get("password")),
		Gender:              get("gender"),
		DateOfBirth:         get("date_of_birth"),
		Bio:                 get("bio"),
		SecurityQuestion:    get("security_question"),
		SecurityAnswer:      get("security_answer"),
		SubscribeNewsletter: getBool("subscribe_newsletter"),
		ProfilePictureUrl:   profilePicURL,
		BannerUrl:           bannerURL,
		CurrentPassword:     strToOptPtr(get("current_password")),
		IsPrivate:           getBool("is_private"), // ✅ ADD THIS
	}

	newPasswordVal := get("password")
	if newPasswordVal == "" {
		updateReq.Password = nil
		updateReq.CurrentPassword = nil
	}

	log.Printf("[API GATEWAY] UpdateProfileHandler: Constructed gRPC request to auth-service: %+v", updateReq)

	res, err := authService.UpdateProfile(ctx, updateReq)
	if err != nil {
		log.Printf("❌ API Gateway: Raw error from authService.UpdateProfile gRPC call: %v", err)

		st, ok := status.FromError(err)
		if ok {
			log.Printf("[API GATEWAY] UpdateProfileHandler: gRPC error - Code: %s, Message: %s", st.Code(), st.Message())
			httpStatus := http.StatusInternalServerError
			switch st.Code() {
			case codes.InvalidArgument, codes.AlreadyExists:
				httpStatus = http.StatusBadRequest
			case codes.Unauthenticated:
				httpStatus = http.StatusUnauthorized
			case codes.NotFound:
				httpStatus = http.StatusNotFound
			case codes.PermissionDenied:
				httpStatus = http.StatusForbidden
			}
			http.Error(w, st.Message(), httpStatus)
		} else {
			log.Printf("[API GATEWAY] UpdateProfileHandler: Non-gRPC error: %s", err.Error())
			http.Error(w, "Failed to update profile: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	log.Printf("[API GATEWAY] UpdateProfileHandler: Successfully called authService.UpdateProfile. Response: %+v", res)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":                        res.Message,
		"email_changed_requires_relogin": res.EmailChangedRequiresRelogin,
	})
}

// @Summary Get Current User Profile
// @Description Mendapatkan informasi profile user yang sedang login
// @Tags User Profile
// @Produce json
// @Security BearerAuth
// @Success 200 {object} UserProfileResponse "User profile retrieved successfully"
// @Failure 401 {object} ErrorResponse "Authentication required"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /me [get]
func GetMyProfileHandler(w http.ResponseWriter, r *http.Request) {
	token := r.Header.Get("Authorization")
	if token == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	ctx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", token))
	res, err := authService.GetMyProfile(ctx, &emptypb.Empty{})
	if err != nil {
		http.Error(w, "Failed to fetch profile", http.StatusInternalServerError)
		return
	}

	// ✅ Fix: response langsung adalah User, bukan wrapper
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user": res, // ← Ubah dari res.User ke res saja
	})
}

// Struktur buat data dari frontend
type RegisterRequest struct {
	Username            string `json:"username"`
	Name                string `json:"name"`
	Email               string `json:"email"`
	Password            string `json:"password"`
	Gender              string `json:"gender"`
	DateOfBirth         string `json:"date_of_birth"`
	ProfilePictureUrl   string `json:"profile_picture_url"`
	BannerUrl           string `json:"banner_url"`
	SecurityQuestion    string `json:"security_question"`
	SecurityAnswer      string `json:"security_answer"`
	SubscribeNewsletter bool   `json:"subscribe_newsletter"`
}

// @Summary User Login
// @Description Authenticate user dengan email dan password
// @Tags Authentication
// @Accept json
// @Produce json
// @Param credentials body LoginRequest true "Login credentials"
// @Success 200 {object} LoginResponse "Login successful"
// @Failure 400 {object} ErrorResponse "Invalid request format"
// @Failure 401 {object} ErrorResponse "Invalid email or password"
// @Failure 403 {object} ErrorResponse "Account is banned"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /login [post]
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := authService.Login(ctx, &pb.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		http.Error(w, "Failed to login", http.StatusInternalServerError)
		return
	}

	if res.User == nil {
		// Misalnya user belum verifikasi, res.User nil
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": res.Message,
		})
		return
	}

	// ✅ Build user data map untuk dikirim ke frontend
	// main.go – di bagian LoginHandler, sebelum encode response
	user := map[string]interface{}{
		"id":                   res.User.Id, // ← tambahin ini
		"name":                 res.User.Name,
		"username":             res.User.Username,
		"email":                res.User.Email,
		"gender":               res.User.Gender,
		"date_of_birth":        res.User.DateOfBirth,
		"profile_picture_url":  res.User.ProfilePictureUrl,
		"banner_url":           res.User.BannerUrl,
		"security_question":    res.User.SecurityQuestion,
		"subscribe_newsletter": res.User.SubscribeNewsletter,
		"bio":                  res.User.Bio,
		"joined_at":            res.User.JoinedAt,
		"role":                 res.User.Role,
		"is_banned":            res.User.IsBanned,
		"is_verified":          res.User.IsVerified,
		"is_private":           res.User.IsPrivate, // ✅ ADD THIS
	}

	// ✅ Kirim full response
	json.NewEncoder(w).Encode(map[string]interface{}{
		"access_token":  res.AccessToken,
		"refresh_token": res.RefreshToken,
		"message":       res.Message,
		"user":          user,
	})
}

// Handler untuk Register
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest

	// Logging saat mulai
	log.Println("[API GATEWAY] 🔄 RegisterHandler triggered")

	// Coba decode JSON dari body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println("[API GATEWAY] ❌ Failed to decode JSON body:", err)
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Log isi payload yang diterima
	log.Printf("[API GATEWAY] ✅ Decoded payload: %+v\n", req)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Kirim ke AuthService via gRPC
	log.Println("[API GATEWAY] 🚀 Calling authService.Register gRPC...")
	res, err := authService.Register(ctx, &pb.RegisterRequest{
		Username:            req.Username,
		Name:                req.Name,
		Email:               req.Email,
		Password:            req.Password,
		Gender:              req.Gender,
		DateOfBirth:         req.DateOfBirth,
		ProfilePictureUrl:   req.ProfilePictureUrl,
		BannerUrl:           req.BannerUrl,
		SecurityQuestion:    req.SecurityQuestion,
		SecurityAnswer:      req.SecurityAnswer,
		SubscribeNewsletter: req.SubscribeNewsletter,
	})

	if err != nil {
		log.Println("[API GATEWAY] ❌ Failed to call Register gRPC:", err)
		http.Error(w, "Failed to register", http.StatusInternalServerError)
		return
	}

	log.Println("[API GATEWAY] ✅ Register gRPC call success")
	log.Printf("[API GATEWAY] 📦 Response: %s\n", res.Message)

	// Kirim response ke frontend
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": res.Message,
	})
}

func VerifyCodeHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := authService.VerifyCode(ctx, &pb.VerifyCodeRequest{
		Email: req.Email,
		Code:  req.Code,
	})
	if err != nil {
		http.Error(w, "Failed to verify code", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": res.Success,
		"message": res.Message,
	})
}

func SendVerificationCodeHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := authService.SendVerificationCode(ctx, &pb.SendVerificationCodeRequest{
		Email: req.Email,
	})
	if err != nil {
		log.Println("Failed to call SendVerificationCode gRPC:", err)
		http.Error(w, "Failed to send verification code", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": res.Message,
	})
}
