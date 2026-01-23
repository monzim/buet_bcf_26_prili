# Logistics Network – API Specification

## 1. Location Management

### 1.1 Create Location

**POST** `/locations`

**Request**

```json
{
  "name": "string",
  "type": "PRODUCER | WAREHOUSE | RETAILER | HOSPITAL",
  "city": "string"
}
```

**Response — 201 Created**

```json
{
  "id": "string (uuid)",
  "name": "string",
  "type": "PRODUCER | WAREHOUSE | RETAILER | HOSPITAL",
  "city": "string"
}
```

**Errors**

- **400 Bad Request** — Missing or invalid fields.

---

### 1.2 List Locations

**GET** `/locations`

**Response — 200 OK**

```json
[
  {
    "id": "string (uuid)",
    "name": "string",
    "type": "PRODUCER | WAREHOUSE | RETAILER | HOSPITAL",
    "city": "string"
  }
]
```

---

## 2. Product Management

### 2.1 Create Product

**POST** `/products`

**Request**

```json
{
  "name": "string",
  "minTemperature": number,
  "maxTemperature": number
}
```

**Response — 201 Created**

```json
{
  "id": "string (uuid)",
  "name": "string",
  "minTemperature": number,
  "maxTemperature": number
}
```

**Errors**

- **400 Bad Request** — Missing or invalid fields.

---

### 2.2 List Products

**GET** `/products`

**Response — 200 OK**

```json
[
  {
    "id": "string (uuid)",
    "name": "string",
    "minTemperature": number,
    "maxTemperature": number
  }
]
```

---

## 3. Storage Management

### 3.1 Create Storage Unit

**POST** `/storage-units`

Creates a storage unit at a location.  
One WAREHOUSE location may have multiple storage units.  
Storage units have a maximum capacity.

**Request**

```json
{
  "locationId": "string (uuid)",
  "minTemperature": number,
  "maxTemperature": number,
  "capacity": number
}
```

**Response — 201 Created**

```json
{
  "id": "string (uuid)",
  "locationId": "string (uuid)",
  "minTemperature": number,
  "maxTemperature": number,
  "capacity": number
}
```

**Errors**

- **400 Bad Request** — Missing or invalid fields.
- **400 Bad Request** — Location ID does not belong to type WAREHOUSE.
- **404 Not Found** — Location does not exist.

---

### 3.2 List Storage Units

**GET** `/storage-units`

**Response — 200 OK**

```json
[
  {
    "id": "string (uuid)",
    "locationId": "string (uuid)",
    "minTemperature": number,
    "maxTemperature": number,
    "capacity": number
  }
]
```

---

## 4. Transport Routes

### 4.1 Create Transport Route

**POST** `/routes`

Defines a directed transport route between two locations.  
Routes can be between -

- PRODUCER and WAREHOUSE, or
- WAREHOUSE and RETAILER, or
- WAREHOUSE and HOSPITAL

Routes have maximum capacity and minimum shipment requirement.

**Request**

```json
{
  "fromLocationId": "string (uuid)",
  "toLocationId": "string (uuid)",
  "capacity": number,
  "minShipment": number
}
```

**Response — 201 Created**

```json
{
  "id": "string (uuid)",
  "fromLocationId": "string (uuid)",
  "toLocationId": "string (uuid)",
  "capacity": number,
  "minShipment": number
}
```

**Errors**

- **400 Bad Request** — Missing or invalid fields.
- **404 Not Found** — Location does not exist.

---

### 4.2 List Routes

**GET** `/routes`

**Response — 200 OK**

```json
[
  {
    "id": "string (uuid)",
    "fromLocationId": "string (uuid)",
    "toLocationId": "string (uuid)",
    "capacity": number,
    "minShipment": number
  }
]
```

---

## 5. Delivery Commitments

### 5.1 Create Demand

**POST** `/demands`

Registers a delivery requirement for a given date.

**Request**

```json
{
  "locationId": "string (uuid)",
  "productId": "string (uuid)",
  "date": "string (YYYY-MM-DD)",
  "minQuantity": number,
  "maxQuantity": number
}
```

**Response — 201 Created**

```json
{
  "id": "string (uuid)",
  "locationId": "string (uuid)",
  "productId": "string (uuid)",
  "date": "string (YYYY-MM-DD)",
  "minQuantity": number,
  "maxQuantity": number
}
```

**Errors**

- **400 Bad Request** — Missing or invalid fields.
- **404 Not Found** — Location or product does not exist.

---

### 5.2 List Demands

**GET** `/demands`

**Response — 200 OK**

```json
[
  {
    "id": "string (uuid)",
    "locationId": "string (uuid)",
    "productId": "string (uuid)",
    "date": "string (YYYY-MM-DD)",
    "minQuantity": number,
    "maxQuantity": number
  }
]
```

---

## 6. Network Insight

### 6.1 Network Summary

**GET** `/network/summary`

Returns a snapshot of the entire logistics network.

**Response — 200 OK**

```json
{
  "locations": "Location[]",
  "products": "Product[]",
  "storageUnits": "StorageUnit[]",
  "routes": "Route[]",
  "demands": "Demand[]"
}
```

---

## 7. Validation APIs

### 7.1 Basic Compatibility Validation

- Validates temperature compatibility of products for all delivery commitments on a given date.
- Rule: allowed temperature range of product must be fully within temperature ranges of any one of the storage-unit of the warehouse where the product is supplied from

**POST** `/temps/validate`

**Request**

```json
{
  "date": "string (YYYY-MM-DD)"
}
```

**Response — 200 OK**

```json
{
  "valid": "boolean"
}
```

or,

```json
{
  "valid": "boolean",
  "issues": "string[]"
}
```

See examples in [seed-apis.md](seed-apis.md) file.

---

### 7.2 Full Logistics Validation

Evaluates whether all delivery commitments on a given date can be fulfilled simultaneously, considering only the following constraints -

- max capacity of routes
- min capacity of routes
- max capacity of storage units

For your convenience, you are only required to implement capacity validations, and can ignore temperature constraints for this API.

**POST** `/network/validate`

**Request**

```json
{
  "date": "string (YYYY-MM-DD)"
}
```

**Response — Feasible**

- return true if no max capacity or min capacity of any route/storage-unit is violated

```json
{
  "feasible": true
}
```

**Response — Infeasible**

- return false if any max capacity or min capacity of any route/storage-unit is violated with issues
- possible issues -
  - **MAX_CAPACITY_VIOLATION**, if max capacity is violated for any route/storage-unit
  - **MIN_CAPACITY_VIOLATION**, if min capacity is violated for any route

```json
{
  "feasible": "boolean",
  "issues": "string[]"
}
```

See examples in [seed-apis.md](seed-apis.md) file.
