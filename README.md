# go-winestro

Simple Go wrapper around the [WINESTRO XML API](https://nephele-s5.de/xml/docs/xml_25.0.php) (version 25.0).

## Go Get
To get the package, execute:

```bash
go get -u github.com/nico0302/go-winestro
```

## Usage

```go
c := winestro.NewClient(uid, "api-user", "api-code", 1)
products, err := c.ListProducts(winestro.ListProductsOptions{IncludeStock: true})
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
|           | `ListProductTypes`           | `getArtikelGruppen`         |
|           | `ListProductGroups`          | `getWarengruppen`           |
|           | `ListProductGroupCategories` | `getWarengruppenKategorien` |
| Customers | `ListCustomers`              | `getKundenGruppe`           |
|           | `ListCustomerGroups`         | `getAdrGrp`                 |
|           | `SendDoubleOptIn`            | `sendDoi`                   |
| Orders    | `CreateOrder`                | `newOrder`                  |
|           | `GetOrderStatus`             | `getAuftragStatus`          |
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
