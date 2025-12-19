import { supabase } from "./supabase";

export async function uploadFile(
  file: File,
  pathPrefix: string
): Promise<string | null> {
  const filePath = `${pathPrefix}/${Date.now()}_${file.name}`;

  const { data, error } = await supabase.storage
    .from("user-media")
    .upload(filePath, file);

  if (error) {
    console.error("Upload error:", error.message);
    return null;
  }

  const { publicUrl } = supabase.storage
    .from("user-media")
    .getPublicUrl(filePath).data;

  return publicUrl || null;
}
