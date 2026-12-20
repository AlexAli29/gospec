import type { Branch, Created, Removed, CatalogItem, EnvelopeListListCatalogItem } from './models.js'

type Equal<A, B> =
  (<T>() => T extends A ? 1 : 2) extends <T>() => T extends B ? 1 : 2 ? true : false
type Expect<T extends true> = T
type Presence = Pick<CatalogItem, 'required' | 'parent' | 'note' | 'label'>
type States = { required: string; parent: string | null; note?: string; label?: string | null }
export type AllStates = Expect<Equal<Presence, States>>
const base: Presence = { required: 'x', parent: null }
const withNull: Presence = { ...base, label: null }
// @ts-expect-error Omission and explicit undefined differ under exactOptionalPropertyTypes.
const explicit: Presence = { ...base, note: undefined }
// @ts-expect-error Parent is nullable but must exist.
const missing: Presence = { required: 'x' }
// @ts-expect-error This optional field can never contain null.
const wrong: Presence = { ...base, note: null }

export type Children = Expect<Equal<Branch['children'], Branch[] | null>>
export type CreatedKind = Expect<Created['kind'] extends 'created' ? true : false>
export type RemovedKind = Expect<Removed['kind'] extends 'removed' ? true : false>
export type Contents = Expect<
  Equal<NonNullable<NonNullable<EnvelopeListListCatalogItem['data']>[number]>[number], CatalogItem>
>
export type Signed = Expect<Equal<CatalogItem['signed'], string>>
export type Unsigned = Expect<Equal<CatalogItem['unsigned'], string>>
export type Fields = Expect<
  Equal<
    Pick<CatalogItem, 'default' | 'a.b' | 'x-extra' | '1st' | 'метка' | 'a/b~c'>,
    {
      default: string
      'a.b': number
      'x-extra': boolean
      '1st': number
      метка: string
      'a/b~c': string
    }
  >
>
export function inspect(event: Created | Removed) {
  if (event.kind === 'created') return event.root.children?.[0]?.name
  return event.reason
}
if (JSON.stringify(explicit).includes('note') || !JSON.stringify(withNull).includes('"label":null'))
  throw Error('presence mismatch')

type Event = Created | Removed
type Post = EnvelopeListListCatalogItem
type RuntimeSchema = { safeParse(input: unknown): { success: boolean } }
function check(value: boolean): asserts value {
  if (!value) throw Error('Advanced wire mismatch')
}
export async function exercise<E extends Event>(
  events: (kind: string) => Promise<E>,
  values: (value: string) => Promise<Post>,
  schemas?: { event: RuntimeSchema; page: RuntimeSchema },
) {
  const created = await events('created')
  const removed = await events('removed')
  check(created.kind === 'created' && inspect(created) === 'empty')
  check(
    created.root.children?.[0]?.children?.length === 0 &&
      created.root.children[1]?.children === null,
  )
  check(removed.kind === 'removed' && inspect(removed) === 'expired')
  if (schemas) {
    check(schemas.event.safeParse(created).success && schemas.event.safeParse(removed).success)
    check(!schemas.event.safeParse({ ...removed, kind: 'unsupported' }).success)
    check(!schemas.event.safeParse({ ...created, root: { name: 'x', children: [{}] } }).success)
  }
  for (const value of ['absent', 'null', 'set']) {
    const page = await values(value)
    const row = page.data?.[0]?.[0]
    check(
      row !== undefined &&
        row.required === 'present' &&
        row.parent === (value === 'set' ? 'yes' : null),
    )
    check('label' in row === (value !== 'absent') && 'note' in row === (value === 'set'))
    check(row.label === (value === 'set' ? 'yes' : value === 'null' ? null : undefined))
    check(row.signed === '-9007199254740993' && row.unsigned === '18446744073709551615')
    check(
      row['a/b~c'] === 'a/b' &&
        row['метка'] === 'ёж' &&
        row['1st'] === 0 &&
        row['a.b'] === 0 &&
        row['x-extra'] === false &&
        row.default === 'name',
    )
    check(
      row.encoded === 'AAH/' && new Date(row.occurred).toISOString() === '2024-02-29T20:59:00.000Z',
    )
    if (schemas) {
      check(schemas.page.safeParse(page).success)
      for (const bad of [{ note: null }, { label: 1 }, { parent: undefined }, { signed: 5 }]) {
        check(!schemas.page.safeParse({ data: [[{ ...row, ...bad }]] }).success)
      }
    }
  }
  console.log('Checked two tagged alternatives and three presence states over HTTP')
}
