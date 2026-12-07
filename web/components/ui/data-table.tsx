"use client"

import type {
  Cell,
  Column,
  ColumnDef,
  Header,
  HeaderGroup,
  Row,
  SortingState,
  Table as TanstackTable,
  Updater,
} from "@tanstack/react-table"
import {
  flexRender,
  getCoreRowModel,
  getSortedRowModel,
  useReactTable,
} from "@tanstack/react-table"
import { atom, useAtom } from "jotai"
import { ArrowDownIcon, ArrowUpIcon, ChevronsUpDownIcon } from "lucide-react"
import type { HTMLAttributes, ReactNode } from "react"
import { createContext, memo, useCallback, useContext } from "react"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import {
  TableBody as TableBodyRaw,
  TableCell as TableCellRaw,
  TableHeader as TableHeaderRaw,
  TableHead as TableHeadRaw,
  Table as TableRaw,
  TableRow as TableRowRaw,
} from "@/components/ui/table"
import { cn } from "@/lib/utils"

export type { ColumnDef } from "@tanstack/react-table"

const sortingAtom = atom<SortingState>([])

export const DataTableContext = createContext<{
  data: unknown[]
  columns: ColumnDef<unknown, unknown>[]
  table: TanstackTable<unknown> | null
}>({
  data: [],
  columns: [],
  table: null,
})

export interface DataTableProviderProps<TData, TValue> {
  columns: ColumnDef<TData, TValue>[]
  data: TData[]
  children: ReactNode
  className?: string
}

export function DataTableProvider<TData, TValue>({
  columns,
  data,
  children,
  className,
}: DataTableProviderProps<TData, TValue>) {
  const [sorting, setSorting] = useAtom(sortingAtom)
  const table = useReactTable({
    data,
    columns,
    getCoreRowModel: getCoreRowModel(),
    getSortedRowModel: getSortedRowModel(),
    onSortingChange: (updater: Updater<SortingState>) => {
      setSorting((prev) =>
        typeof updater === "function" ? updater(prev) : updater
      )
    },
    state: {
      sorting,
    },
  })

  return (
    <DataTableContext.Provider
      value={{
        data,
        columns: columns as ColumnDef<unknown, unknown>[],
        table: table as TanstackTable<unknown>,
      }}
    >
      <TableRaw className={className}>{children}</TableRaw>
    </DataTableContext.Provider>
  )
}

export interface DataTableHeadProps {
  header: Header<unknown, unknown>
  className?: string
}

export const DataTableHead = memo(({ header, className }: DataTableHeadProps) => (
  <TableHeadRaw className={className} key={header.id}>
    {header.isPlaceholder
      ? null
      : flexRender(header.column.columnDef.header, header.getContext())}
  </TableHeadRaw>
))

DataTableHead.displayName = "DataTableHead"

export interface DataTableHeaderGroupProps {
  headerGroup: HeaderGroup<unknown>
  children: (props: { header: Header<unknown, unknown> }) => ReactNode
}

export const DataTableHeaderGroup = ({
  headerGroup,
  children,
}: DataTableHeaderGroupProps) => (
  <TableRowRaw key={headerGroup.id}>
    {headerGroup.headers.map((header) => children({ header }))}
  </TableRowRaw>
)

export interface DataTableHeaderProps {
  className?: string
  children: (props: { headerGroup: HeaderGroup<unknown> }) => ReactNode
}

export const DataTableHeader = ({ className, children }: DataTableHeaderProps) => {
  const { table } = useContext(DataTableContext)

  return (
    <TableHeaderRaw className={className}>
      {table?.getHeaderGroups().map((headerGroup) => children({ headerGroup }))}
    </TableHeaderRaw>
  )
}

export interface DataTableColumnHeaderProps<TData, TValue>
  extends HTMLAttributes<HTMLDivElement> {
  column: Column<TData, TValue>
  title: string
}

export function DataTableColumnHeader<TData, TValue>({
  column,
  title,
  className,
}: DataTableColumnHeaderProps<TData, TValue>) {
  const handleSortAsc = useCallback(() => {
    column.toggleSorting(false)
  }, [column])

  const handleSortDesc = useCallback(() => {
    column.toggleSorting(true)
  }, [column])

  if (!column.getCanSort()) {
    return <div className={cn(className)}>{title}</div>
  }

  return (
    <div className={cn("flex items-center space-x-2", className)}>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button
            className="-ml-3 data-[state=open]:bg-accent"
            variant="ghost"
          >
            <span>{title}</span>
            {column.getIsSorted() === "desc" ? (
              <ArrowDownIcon className="ml-2 h-4 w-4" />
            ) : column.getIsSorted() === "asc" ? (
              <ArrowUpIcon className="ml-2 h-4 w-4" />
            ) : (
              <ChevronsUpDownIcon className="ml-2 h-4 w-4" />
            )}
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start">
          <DropdownMenuItem onClick={handleSortAsc}>
            <ArrowUpIcon className="mr-2 h-3.5 w-3.5 text-muted-foreground/70" />
            Asc
          </DropdownMenuItem>
          <DropdownMenuItem onClick={handleSortDesc}>
            <ArrowDownIcon className="mr-2 h-3.5 w-3.5 text-muted-foreground/70" />
            Desc
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  )
}

export interface DataTableCellProps {
  cell: Cell<unknown, unknown>
  className?: string
}

export const DataTableCell = ({ cell, className }: DataTableCellProps) => (
  <TableCellRaw className={className}>
    {flexRender(cell.column.columnDef.cell, cell.getContext())}
  </TableCellRaw>
)

export interface DataTableRowProps
  extends Omit<React.ComponentProps<"tr">, "children"> {
  row: Row<unknown>
  children: (props: { cell: Cell<unknown, unknown> }) => ReactNode
}

export const DataTableRow = ({ row, children, className, ...props }: DataTableRowProps) => (
  <TableRowRaw
    className={cn("hover:bg-muted", className)}
    data-state={row.getIsSelected() && "selected"}
    key={row.id}
    {...props}
  >
    {row.getVisibleCells().map((cell) => children({ cell }))}
  </TableRowRaw>
)

export interface DataTableBodyProps {
  children: (props: { row: Row<unknown> }) => ReactNode
  className?: string
}

export const DataTableBody = ({ children, className }: DataTableBodyProps) => {
  const { columns, table } = useContext(DataTableContext)
  const rows = table?.getRowModel().rows

  return (
    <TableBodyRaw className={className}>
      {rows?.length ? (
        rows.map((row) => children({ row }))
      ) : (
        <TableRowRaw>
          <TableCellRaw className="h-24 text-center" colSpan={columns.length}>
            No results.
          </TableCellRaw>
        </TableRowRaw>
      )}
    </TableBodyRaw>
  )
}
