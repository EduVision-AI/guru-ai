import axios from "axios";
import { getBackendBaseUrl } from "./backend";

const instance = axios.create({
  baseURL: getBackendBaseUrl(),
  headers: { "Content-Type": "application/json" },
  timeout: 15000,
});

export default instance;

export async function safePost<T = any>(url: string, data?: unknown) {
  const res = await instance.post<T>(url, data);
  return res.data;
}
