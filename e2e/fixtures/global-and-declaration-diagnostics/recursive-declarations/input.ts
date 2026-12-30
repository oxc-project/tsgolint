type RecursiveArray = RecursiveArray[]
type Copy<T> = T extends object ? { [K in keyof T]: Copy<T[K]> } : T
declare function copy<T>(value: T): Copy<T>
export const result = copy({ value: [] as RecursiveArray })
