# Auchan Portugal

Public search, category browsing and product lookup work without credentials.
Account commands are experimental and remain unverified.

Use the URL in
the search result for product and add. Use a cart line ID for update or remove.

```sh
./life auchan search arroz
./life auchan category /pt/alimentacao/mercearia/arroz-e-massa/arroz/
./life auchan product URL
./life auchan login
./life auchan orders
./life auchan order ORDER_ID
./life auchan cart
./life auchan add URL --quantity 2
./life auchan update PRODUCT_ID --quantity 3
./life auchan remove PRODUCT_ID
```

Account commands need Chrome or Chromium and AUCHAN_EMAIL and AUCHAN_PASSWORD.
Add increments by whole units. Update sets an absolute quantity. Check the
product unit before confirming. Store prices can differ from public listings.
Checkout and payment are out of scope.

Cart changes return a preview and token. Review quantities before repeating
the same command with `--confirm TOKEN`. Check the cart after an interruption.
A multi-unit addition can partially complete.

[Back to the CLI reference](cli.md)
