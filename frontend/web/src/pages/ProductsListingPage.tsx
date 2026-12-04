import { useState } from 'react'
import Shelf, { type ShelfLevelData, type ShelfPrice } from '../components/Shelf/Shelf'

const levels: ShelfLevelData[] = [
  {
    id: 'level-1',
    prices: [
      { id: 'product-1', label: 'Sản phẩm 1', price: 120000, stock: 10 },
      { id: 'product-2', label: 'Sản phẩm 2', price: 250000, stock: 8 },
    ],
  },
  {
    id: 'level-2',
    prices: [
      { id: 'product-3', label: 'Sản phẩm 3', price: 890000, stock: 5 },
      { id: 'product-4', label: 'Sản phẩm 4', price: 450000, stock: 12 },
    ],
  },
  {
    id: 'level-3',
    prices: [
      { id: 'product-5', label: 'Sản phẩm 5', price: 75000, stock: 20 },
      { id: 'product-6', label: 'Sản phẩm 6', price: 320000, stock: 7 },
    ],
  },
]

const ProductsListingPage = () => {
  const [stocks] = useState<Record<string | number, number>>({
    'product-1': 10,
    'product-2': 8,
    'product-3': 5,
    'product-4': 12,
    'product-5': 20,
    'product-6': 7,
  })

  const [selected, setSelected] = useState<Record<string | number, number>>({
    'product-1': 0,
    'product-2': 0,
    'product-3': 0,
    'product-4': 0,
    'product-5': 0,
    'product-6': 0,
  })

  const handleSelectionChange = (item: ShelfPrice, value: number) => {
    if (item.id != null) {
      setSelected((current) => ({ ...current, [item.id!]: value }))
    }
  }

  return (<>
    <div>ProductsListingPage</div>
    <Shelf
      levels={levels.map((level) => ({
        ...level,
        prices: level.prices?.map((item) => ({
          ...item,
          stock: item.id != null ? stocks[item.id] : item.stock,
          selected: item.id != null ? selected[item.id] : item.selected,
        })),
      }))}
      currency="₫"
      onSelectionChange={handleSelectionChange}
    />
  </>
  )
}

export default ProductsListingPage