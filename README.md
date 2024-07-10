# Welcome to Coupon API!

This project was created to study Golang

![Coupons](https://aspro.ru/upload/iblock/a9c/aspro_blog_image.jpg)

### Installation
1. Go to the root directory /coupons
2. Run the command `cp .env.example .env`
3. Run the command `docker-compose up -d`
4. Run the command `docker-compose exec app bash`
5. Run the command `make migrate`

### Tooltips in the console

- Generate proto package file `make proto-gen`
- Generate migration file `make migration name={migration name}`
- Migrate file `make migrate step=1` ("step" is an optional)
- Rollback migration `make migrate-down step=1` ("step" is an optional)
- Install latest migration version `make migration-version v={version}`