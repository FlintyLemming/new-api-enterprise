/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import {
  flexRender,
  getCoreRowModel,
  useReactTable,
} from '@tanstack/react-table'
import { render, screen } from '@testing-library/react'
import { expect, test } from 'vitest'

import { usageLogSchema } from '../../data/schema'
import type { LogOtherData } from '../../types'
import { useCommonLogsColumns } from '../columns/common-logs-columns'

function TimingCell(props: { other: LogOtherData }) {
  const table = useReactTable({
    data: [
      usageLogSchema.parse({
        id: 1,
        user_id: 1,
        created_at: 1788840000,
        type: 2,
        content: '',
        model_name: 'jev-1.14.0',
        use_time: 1,
        other: JSON.stringify(props.other),
      }),
    ],
    columns: useCommonLogsColumns(true, false),
    getCoreRowModel: getCoreRowModel(),
  })
  const cell = table
    .getRowModel()
    .rows[0].getAllCells()
    .find((item) => item.column.id === 'use_time')
  if (!cell) throw new Error('The log must have a timing column')
  return <>{flexRender(cell.column.columnDef.cell, cell.getContext())}</>
}

// A task that finished at submit is logged with the time its upstream
// answered; the timing column shows it like the first token of a stream.
test('a synchronous task log shows its first token time beside the duration', () => {
  render(
    <TimingCell
      other={{ is_task: true, task_sync: true, frt: 1200, duration_ms: 1500 }}
    />
  )
  expect(screen.getByText('First token')).toBeVisible()
  expect(screen.getByText('1.2s')).toBeVisible()
  expect(screen.getByText('1.5s')).toBeVisible()
})

test('a synchronous task log without a first token time shows only the duration', () => {
  render(
    <TimingCell other={{ is_task: true, task_sync: true, duration_ms: 1500 }} />
  )
  expect(screen.queryByText('First token')).not.toBeInTheDocument()
  expect(screen.getByText('1.5s')).toBeVisible()
})
