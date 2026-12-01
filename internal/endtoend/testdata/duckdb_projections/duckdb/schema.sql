CREATE TABLE sales (
  region VARCHAR NOT NULL,
  sale_year INTEGER NOT NULL,
  units INTEGER NOT NULL,
  note VARCHAR
);

CREATE TABLE details (
  sale_year INTEGER NOT NULL,
  price DECIMAL(10, 2)
);

CREATE TYPE reporting_years AS ENUM ('2024', '2025');
