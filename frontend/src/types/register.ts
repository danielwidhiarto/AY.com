export type RegisterStep1Data = {
  name: string;
  username: string;
  email: string;
  month: string;
  day: string;
  year: string;
};

export type RegisterStep2Data = {
  password: string;
  gender: "male" | "female";
};

export type RegisterStep3Data = {
  profilePicture: string;
  banner: string;
  securityQuestion: string;
  securityAnswer: string;
  subscribeNewsletter: boolean;
};
