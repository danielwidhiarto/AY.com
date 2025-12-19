import { writable } from "svelte/store";
export type RegisterFormData = {
  username: string;
  name: string;
  email: string;
  password: string;
  gender: string;
  date_of_birth: string;
  profile_picture_url: string;
  banner_url: string;
  security_question: string;
  security_answer: string;
  subscribe_newsletter: boolean;
};

export const registerData = writable<Partial<RegisterFormData>>({});
