# Welcome to Coupon API!

This project was created to study Golang

![Some silly goose with a knife](https://aspro.ru/upload/iblock/a9c/aspro_blog_image.jpg)

### Tooltips in the console

- Generate proto package file `make proto-gen`
- Generate migration file `make migration name={migration name}`
- Migrate file `make migrate step=1`
- Rollback migration `make migrate-down step=1`
- Install latest migration version `make migration-version v={version}`
- Update golang dependencies `go mod tidy -v`