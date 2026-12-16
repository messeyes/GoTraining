### Packages

todo arquivo deve ter uma declaração de pacote na primeira linha, apenas comentários podem vir antes do nome do pacote.

para chamar qualquer símbolo exportado de um pacote deverá colocar o nome do pacote com '.' e o que deseja importar

_ex:_

    func main(){
        fmt.Println("learning Go")
    }


se por algum motivo desejar mudar o nome do pacote ( o que não é muito utilizado, normalmente quando fazem isso é porque usam pacotes de terceiros e o nome é extenso ) seria mais ou menos assim: 

    package main

    import (
        meuPacote "encoding/json"
        "fmt"
    )

    func main(){
        fmt.Println("learning Go")

        meuPacote.Marshal()
    }


caso queira importar dois pacotes com o mesmo nome terá que renomear obrigatoriamente um deles!


pacotes podem ser importados com varios tipos de import statement

_ex:_

    import "fmt"
    import "encoding/json"

    //padrão esperado em go
    import (
        "fmt"
        "encoding/json"
    )

    //dot import não é recomendado em go 
    import(
        . "fmt
    )



## Alguns pacotes interessantes de Go


https://github.com/gin-gonic/gin: framework web

https://github.com/labstack/echo: framework web

https://github.com/tidwall/gjson: extração rápida de valores de JSON sem precisar criar structs completas

https://github.com/jmoiron/sqlx: estende o database/sql padrão com facilidades como scan direto para structs

https://github.com/go-gorm/gorm: banco de dados ORM

https://github.com/spf13/viper: gerenciamento de configurações (arquivos, flags, variáveis de ambiente)

https://github.com/joho/godotenv: carregamento simples de variáveis a partir de arquivos .env

https://github.com/spf13/cobra: padrão de fato para criar ferramentas de linha de comando (CLIs) robustas

https://github.com/urfave/cli: alternativa mais simples e direta para CLIs

https://github.com/uber-go/zap e https://github.com/rs/zerolog: logs estruturados, com foco especial em alta performance no caso do zap

https://github.com/stretchr/testify: util para testes

https://pkg.go.dev/golang.org/x/sync/errgroup: gerencia go routines que podem retornar erros

https://github.com/go-chi/chi: router 