import { createClient } from "@supabase/supabase-js";

const supabaseUrl = "https://cafpiyfcyzzglwpuulgv.supabase.co";
const supabaseAnonKey =
  "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJzdXBhYmFzZSIsInJlZiI6ImNhZnBpeWZjeXp6Z2x3cHV1bGd2Iiwicm9sZSI6ImFub24iLCJpYXQiOjE3NDU5MDI4OTEsImV4cCI6MjA2MTQ3ODg5MX0.NAbWZlYKzPqVRKT_bkZGq_X8cLQMkEriUTcjwmqEdL0";

export const supabase = createClient(supabaseUrl, supabaseAnonKey);
