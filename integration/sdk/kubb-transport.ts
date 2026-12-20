// Kubb's importPath contract with the official Axios transport.
import axios, { type AxiosError, type AxiosRequestConfig, type AxiosResponse } from 'axios'
export type RequestConfig<T = unknown> = AxiosRequestConfig<T>
export type ResponseErrorConfig<T> = AxiosError<T>
export type Client = <T, E, D>(request: RequestConfig<D>) => Promise<AxiosResponse<T, D>>
const request: Client = <T, E, D>(config: RequestConfig<D>) =>
  axios.request<T, AxiosResponse<T, D>, D>(config)
export default request
