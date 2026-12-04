
import { useEffect, useState } from "react";
import "./Shelf.css";

export interface ShelfPrice {
  id?: string | number;
  price: number | string | null;
  currency?: string;
  label?: string;
  stock?: number;
  selected?: number;
}

export interface ShelfLevelData {
  id?: string | number;
  prices?: ShelfPrice[];
}

interface PriceTagProps {
  price: number | string | null;
  currency?: string;
  label?: string;
}

interface ShelfLevelProps {
  prices?: ShelfPrice[];
  onStockChange?: (item: ShelfPrice, stock: number) => void;
  onSelectionChange?: (item: ShelfPrice, selected: number) => void;
}

export interface ShelfProps {
  levels?: ShelfLevelData[];
  currency?: string;
  onStockChange?: (item: ShelfPrice, stock: number) => void;
  onSelectionChange?: (item: ShelfPrice, selected: number) => void;
}

function PriceTag({
  price,
  currency = "₫",
  label = "",
}: PriceTagProps) {
  return (
    <div className="price-tag">
      {label && <span className="price-label">{label}</span>}
      <span className="price-value">
        {price != null
          ? `${Number(price).toLocaleString("vi-VN")} ${currency}`
          : ""}
      </span>
    </div>
  );
}

function StockProduct({
  item,
  index,
  onSelectionChange,
}: {
  item: ShelfPrice;
  index: number;
  onSelectionChange?: (item: ShelfPrice, selected: number) => void;
}) {
  const stock = Math.max(0, item.stock ?? 0);
  const [selected, setSelected] = useState(
    Math.min(stock, Math.max(0, item.selected ?? 0))
  );

  useEffect(() => {
    setSelected((current) => Math.min(stock, Math.max(0, current)));
  }, [stock]);

  const updateSelected = (nextSelected: number) => {
    const safeSelected = Math.min(stock, Math.max(0, nextSelected));
    setSelected(safeSelected);
    onSelectionChange?.(item, safeSelected);
  };

  return (
    <div className="stock-product" key={item.id ?? index}>
      <div className="stock-controls">
        <button
          type="button"
          className="stock-button"
          aria-label={`Giảm số lượng chọn ${item.label ?? "sản phẩm"}`}
          onClick={() => updateSelected(selected - 1)}
        >
          −
        </button>
        <span className="stock-value">Chọn: {selected} / {stock}</span>
        <button
          type="button"
          className="stock-button"
          aria-label={`Tăng số lượng chọn ${item.label ?? "sản phẩm"}`}
          onClick={() => updateSelected(selected + 1)}
        >
          +
        </button>
      </div>
      <div className="product-box">
        {item.label && <span>{item.label}</span>}
      </div>
    </div>
  );
}

function ShelfLevel({ prices = [], onSelectionChange }: ShelfLevelProps) {
  return (
    <div className="shelf-level">
      <div className="shelf-back">
        <div className="product-list">
          {prices.map((item, index) => (
            <StockProduct
              key={item.id ?? index}
              item={item}
              index={index}
              onSelectionChange={onSelectionChange}
            />
          ))}
        </div>
      </div>

      <div className="shelf-surface" />

      <div className="shelf-front">
        <div className="price-list">
          {prices.map((item, index) => (
            <PriceTag
              key={item.id ?? index}
              price={item.price}
              currency={item.currency ?? "₫"}
              label={item.label}
            />
          ))}
        </div>
      </div>
    </div>
  );
}

export default function Shelf({
  levels = [],
  currency = "₫",
  onSelectionChange,
}: ShelfProps) {
  const fixedLevels = Array.from({ length: 3 }, (_, index) =>
    levels[index] ?? { id: `fixed-level-${index + 1}`, prices: [] }
  );

  return (
    <div className="shelf-container">
      <div className="shelf-frame">
        <div className="shelf-top" />

        <div className="shelf-content">
          {fixedLevels.map((level, index) => (
            <ShelfLevel
              key={level.id ?? index}
              prices={(level.prices ?? []).map((item) => ({
                ...item,
                currency: item.currency ?? currency,
              }))}
              onSelectionChange={onSelectionChange}
            />
          ))}
        </div>

        <div className="shelf-bottom" />
      </div>

      <div className="shelf-ground" />
    </div>
  );
}
