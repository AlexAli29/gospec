export function check(value: boolean): asserts value {
  if (!value) throw Error('Unexpected wire contract')
}
export function wire(response: Response, status: number, route: string) {
  check(response.status === status && response.headers.get('x-route') === route)
  if (status !== 204)
    check(response.headers.get('content-type')?.startsWith('application/json') === true)
}
