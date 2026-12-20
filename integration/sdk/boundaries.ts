import { getValues, type CatalogItem } from './client.js'

type Equal<A, B> =
  (<T>() => T extends A ? 1 : 2) extends <T>() => T extends B ? 1 : 2 ? true : false
type Expect<T extends true> = T
type FourStates = Pick<CatalogItem, 'required' | 'parent' | 'note' | 'label'>
export type Checked = Expect<
  Equal<
    FourStates,
    { required: string; parent: string | null; note?: string; label?: string | null }
  >
>
const initial: FourStates = { required: 'x', parent: null }
const withNull: FourStates = { ...initial, label: null }
// @ts-expect-error An omitted property cannot be supplied as undefined.
const invalid: FourStates = { ...initial, label: undefined }
// @ts-expect-error A nullable key is still mandatory.
const incomplete: FourStates = { required: 'x' }
// @ts-expect-error The server omits a zero note and cannot emit null here.
const invalidNote: FourStates = { ...initial, note: null }

function check(value: boolean): asserts value {
  if (!value) throw Error('value boundary mismatch')
}
check(JSON.stringify(withNull).includes('"label":null'))
check(!JSON.stringify(invalid).includes('label'))
for (const value of ['absent', 'null', 'set']) {
  const reply = await getValues({ value })
  check(reply.status === 200)
  const row = reply.data.data?.[0]?.[0]
  check(row !== undefined && row !== null)
  check(row.required === 'present' && row.parent === (value === 'set' ? 'yes' : null))
  check('label' in row === (value !== 'absent'))
  check(row.label === (value === 'set' ? 'yes' : value === 'null' ? null : undefined))
  check('note' in row === (value === 'set'))
  check(row['a/b~c'] === 'a/b' && row['метка'] === 'ёж' && row['1st'] === 0 && row['a.b'] === 0)
  check(row['x-extra'] === false && row.default === 'name')
  check(row.encoded === 'AAH/' && row.occurred === '2024-02-29T23:59:00+03:00')
  check(row.signed === '-9007199254740993' && row.unsigned === '18446744073709551615')
}
