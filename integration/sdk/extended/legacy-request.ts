// Installed by the generator's --request option. This transport is scoped to
// the common JSON profile and rejects unsupported request modes explicitly.
import axios from 'axios'
import { ApiError } from './ApiError'
import type { ApiRequestOptions } from './ApiRequestOptions'
import { CancelablePromise } from './CancelablePromise'
import type { OpenAPIConfig } from './OpenAPI'

export function request<T>(
  config: OpenAPIConfig,
  options: ApiRequestOptions,
): CancelablePromise<T> {
  return new CancelablePromise((resolve, reject, onCancel) => {
    if (
      config.TOKEN ||
      config.HEADERS ||
      config.USERNAME ||
      config.PASSWORD ||
      options.cookies ||
      options.formData ||
      options.responseHeader ||
      (options.mediaType && options.mediaType !== 'application/json')
    ) {
      throw new Error('Unsupported transport option in legacy JSON profile')
    }
    const path = options.url.replace(/\{([^}]+)\}/g, (_, key: string) => {
      const value: unknown = options.path?.[key]
      if (typeof value !== 'string') throw new Error('Missing string path parameter ' + key)
      return (config.ENCODE_PATH ?? encodeURIComponent)(value)
    })
    const controller = new AbortController()
    onCancel(() => controller.abort())
    const url = new URL(path, config.BASE).toString()
    const body: unknown = options.body
    axios
      .request<T>({
        url,
        method: options.method,
        signal: controller.signal,
        withCredentials: config.WITH_CREDENTIALS,
        headers: {
          ...options.headers,
          ...(options.mediaType ? { 'Content-Type': options.mediaType } : {}),
        },
        params: options.query,
        data: body,
        validateStatus: () => true,
      })
      .then((response) => {
        const { status, statusText, data } = response
        if (status >= 200 && status < 300) {
          resolve(data)
          return
        }
        reject(
          new ApiError(
            options,
            { url, body: data, ok: false, status, statusText },
            options.errors?.[status] ?? statusText,
          ),
        )
      }, reject)
  })
}
