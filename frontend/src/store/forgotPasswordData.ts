// src/store/forgotPasswordData.ts
import { writable } from "svelte/store";

export type ForgotPasswordDataType = {
  email?: string;
  securityQuestion?: string;
  // Anda bisa tambahkan field lain jika diperlukan antar step, misal reset_token
};

export const forgotPasswordData = writable<ForgotPasswordDataType>({});
