# go-winestro

Simple Go wrapper around the [WINESTRO XML API](https://nephele-s5.de/xml/docs/xml_25.0.php) (version 25.0).

## Go Get
To get the package, execute:

```bash
go get github.com/nico0302/go-winestro
```

## Usage

```go
c := winestro.NewClientFromConfig(&winestro.Config{
	UID: uid, User: "api-user", Code: "api-code", ShopID: 1,
	MinInterval: time.Second, // shared by all calls of this client
})
products, err := c.ListProducts(ctx, winestro.ListProductsOptions{IncludeStock: true})
```

- **Exact numbers.** Amounts and measured values are `Decimal`, the digits as text. They are never rounded.
- **Units are in the names** and values are not converted: `CarbohydratesGramsPerLiter`, but `FatGramsPer100ml`.
- **Unknown is not 0.** Empty numbers, dates and flags are `nil`, empty texts are `""`. A field that cannot be read is `nil` too, and its XML tag is in `Warnings`.
- **Errors never contain the body of an answer**, because it could hold customer data. `APIError.Message` is the error text of WINESTRO.
- **Read-only client.** A transport that blocks every action you do not name, whatever the code calls:

```go
Config{HTTPClient: &http.Client{Timeout: time.Minute, Transport: winestro.AllowActions(nil, "getArtikel", "getAuftragStatus")}}
```

Methods follow one scheme: `List*` returns a collection, `Get*` a single object
(`winestro.ErrNotFound` if there is none), `Create*`/`Update*` change data.
API errors are returned as `*winestro.APIError`.

| Area      | Method                       | API action                  |
|-----------|------------------------------|-----------------------------|
| Settings  | `GetSettings`                | `getEinstellungen`          |
| Products  | `ListProducts`, `GetProduct` | `getArtikel`                |
|           | `GetStock`                   | `getBestand`                |
|           | `CreateProduct`              | `addWein`                   |
|           | `GetExpertise`               | `getExpertise`              |
|           | `ListProductCategories`      | `getArtikelGruppen`         |
|           | `ListProductGroups`          | `getWarengruppen`           |
|           | `ListProductGroupCategories` | `getWarengruppenKategorien` |
| Customers | `ListCustomers`              | `getKundenGruppe`           |
|           | `ListCustomerGroups`         | `getAdrGrp`                 |
|           | `SendDoubleOptIn`            | `sendDoi`                   |
| Orders    | `CreateOrder`                | `newOrder`                  |
|           | `GetOrder`                   | `getAuftragStatus`          |
|           | `UpdateOrderStatus`, `UpdateOrderWithdrawal` | `setAuftragStatus` |
| Vouchers  | `ListVouchers`               | `getGutscheine`             |
|           | `ValidateVoucher`            | `validateGutschein`         |
|           | `RedeemVoucher`              | `gutscheinEinloesen`        |
|           | `CreateVoucher`              | `setGutschein`              |
| Rooms     | `ListRooms`                  | `getZimmer`                 |
|           | `ListRoomBookings`           | `getZimmerStatus`           |
| News      | `ListNews`                   | `getNewsPrev`               |
|           | `GetNews`                    | `getNews`                   |

The deprecated `getArtikelDetail` is not wrapped; use `GetProduct`.

## Changes from v0

- Every method takes a `context.Context` first.
- New types: `Decimal` instead of floats and number texts, pointers for optional values, `ProcessingStatus`, `SalutationFormat` and `TaxType` instead of codes, `int64` for order numbers. Customer numbers stay texts, because they can contain letters.
- `UnsaturatedFat` was wrong and is now `SaturatedFatGramsPer100ml`, also in `NewProduct`.
- A plain `+` in a SKU stays a `+`; it became a space before.
- `ModifiedAt` is read as German local time.
- Renamed types: `OrderStatus` → `Order`, `OrderPosition` → `OrderItem`, the former `Order` and `OrderItem` → `NewOrder` and `NewOrderItem`, `ProductType` → `ProductCategory`, `ProductNuance` and `ProductAward` → `NamedImage`. `ProductResp` and `CustomersResp` are gone.
- Renamed methods: `ListProductTypes` → `ListProductCategories`, `GetOrderStatus` → `GetOrder`.
- Most fields of `Product` and `Customer` have clearer names, and the JSON names changed with them.
- `Order` has no invoice amount: WINESTRO documents it as unreliable.
