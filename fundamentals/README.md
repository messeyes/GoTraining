# Fundamentals

### estrutura de um programa Go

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



###  package internal
 -> só pode ter importado dentro do pacote que ele foi criado ("pai)

    example/
    |
    | - - categories/
    |     |
    |     | -  internal/domain.go -> só acessivel por categories/
    |     |
    |     | - category.go
    |
    |
    | - - products/
    |     |
    |     | - internal/domain.go -> só acessival por products/
    |     |
    |     | - product.go



### módulos

módulos são utilizados para organizar projetos Go e gerenciar suas dependências.

para iniciar um módulo, execute:

    go mod init example.com/hello


isso cria o arquivo `go.mod`, que contém informações sobre o módulo e sua versão do Go.

_exemplo:_


    module example.com/hello

    go 1.16


**principais comandos:**

    go run hello.go  // executa o programa
    go test          // executa os testes
    go build         // compila o programa


cada projeto Go precisa ter um módulo inicializado para utilizar esses comandos no contexto do módulo.

### documentação

Go possui ferramentas próprias para consultar a documentação dos pacotes e funções.

`go doc` permite consultar a documentação diretamente pelo terminal.


    go doc fmt


também é possível instalar o `pkgsite`, ferramenta utilizada para visualizar a documentação em uma interface web.


    go install golang.org/x/pkgsite/cmd/pkgsite@latest


Para abrir a documentação do projeto atual:


    pkgsite -open .


---

## funções

### parâmetros

uma função pode receber parâmetros e retornar valores.


    func Hello(name string) string {
        return "Hello, " + name
    }


- `Hello`: nome da função.
- `name`: parâmetro recebido.
- `string`: tipo do parâmetro.
- `string` após os parênteses: tipo do retorno.

quando existem vários parâmetros do mesmo tipo, podemos declarar o tipo apenas uma vez.

    func Hello(name, language string) string {
        return "Hello, " + name
    }

### valores de retorno nomeados

Go permite declarar o nome de uma variável de retorno diretamente na assinatura da função.

    func greetingPrefix(language string) (prefix string) {
        prefix = "Hello, "
        return
    }


- `prefix string`: declara uma variável chamada `prefix` do tipo `string`.
- a variável recebe automaticamente o valor zero do seu tipo.
- `return` sem argumentos retorna o valor atribuído à variável nomeada.

também seria possível escrever:

    return prefix

---

## constantes

### agrupamento de constantes

podemos declarar várias constantes dentro de um mesmo bloco utilizando `const()`.


    const (
        spanish = "Spanish"
        french  = "French"

        englishHelloPrefix = "Hello, "
        spanishHelloPrefix = "Hola, "
        frenchHelloPrefix  = "Bonjour, "
    )


o agrupamento ajuda a organizar constantes relacionadas.

### magic strings

são valores escritos diretamente no código, sem uma constante ou identificação que explique seu significado.

_exemplo:_

    if language == "Spanish" {
        return "Hola, " + name
    }


podemos substituir esses valores por constantes:

    const spanish = "Spanish"
    const spanishHelloPrefix = "Hola, "

    if language == spanish {
        return spanishHelloPrefix + name
    }

isso facilita a manutenção e evita repetição de valores.

---

## estruturas condicionais

### switch

`switch` permite verificar diferentes possibilidades de um mesmo valor, sendo uma alternativa ao uso de vários `if`.

    switch language {
    case "Spanish":
        prefix = "Hola, "
    case "French":
        prefix = "Bonjour, "
    default:
        prefix = "Hello, "
    }

- `switch`: inicia a estrutura de seleção.
- `case`: representa uma condição possível.
- `default`: executado quando nenhum dos casos anteriores corresponde ao valor.

não é necessário utilizar `break` para sair de um `case` em Go, pois o comportamento padrão não continua para o próximo caso.

---

## declaração e atribuição de variáveis

### := e =

existem duas formas importantes de trabalhar com variáveis:

**`:=` declaração curta**

declara uma nova variável e atribui um valor. O Go infere automaticamente o tipo.

    name := "Chris"

**`=` atribuição**

Altera o valor de uma variável que já foi declarada.

    name = "Elodie"


Não podemos utilizar `:=` para simplesmente reatribuir uma variável já existente no mesmo escopo.

---

### testes

Go possui uma biblioteca de testes integrada, chamada `testing`, não sendo necessário instalar frameworks externos para começar a testar o código.

Os testes devem ficar em arquivos com o sufixo `_test.go`.

    package main

    import "testing"

    func TestHello(t *testing.T) {
        got := Hello()
        want := "Hello, Go"

        if got != want {
            t.Errorf("got %q want %q", got, want)
        }
    }

**regras para criar testes:**

- O arquivo precisa terminar com `_test.go`.
- A função de teste precisa começar com `Test`.
- A função recebe um único argumento do tipo `*testing.T`.
- É necessário importar o pacote `testing`.

### t.Errorf

`Errorf` é um método utilizado para informar que um teste falhou, exibindo uma mensagem formatada.

    t.Errorf("got %q want %q", got, want)

- `got`: valor obtido no teste.
- `want`: valor esperado.
- `%q`: apresenta o valor entre aspas duplas.

## Test-Driven Development (TDD)

TDD é uma abordagem de desenvolvimento em que os testes são escritos antes da implementação do código.

O processo segue um ciclo:

1. Escrever um teste que falha.
2. Executar o teste e verificar a falha.
3. Escrever o mínimo de código necessário para passar no teste.
4. Executar os testes novamente.
5. Refatorar o código sem alterar seu comportamento.

### subtests

subtests permitem dividir um teste em diferentes cenários utilizando `t.Run()`.

    func TestHello(t *testing.T) {
        t.Run("saying hello to people", func(t *testing.T) {
            got := Hello("Chris", "")
            want := "Hello, Chris"

            if got != want {
                t.Errorf("got %q want %q", got, want)
            }
        })

        t.Run("empty string defaults to world", func(t *testing.T) {
            got := Hello("", "")
            want := "Hello, World"

            if got != want {
                t.Errorf("got %q want %q", got, want)
            }
         })
    }


cada `t.Run()` representa um cenário independente dentro do teste principal.

### funções auxiliares de teste

podemos criar funções auxiliares para evitar repetir verificações nos testes.


    func assertCorrectMessage(t testing.TB, got, want string) {
        t.Helper()

        if got != want {
            t.Errorf("got %q want %q", got, want)
        }
    }

- `testing.TB`: interface implementada por `*testing.T` e `*testing.B`.
- `t.Helper()`: identifica a função como auxiliar de teste.
- Quando ocorre uma falha, ajuda a apontar a linha em que a função auxiliar foi chamada, em vez de apontar apenas para seu interior.

dessa forma, podemos reutilizar a função em diferentes cenários:

```go
func TestHello(t *testing.T) {
    got := Hello("Chris", "")
    want := "Hello, Chris"

    assertCorrectMessage(t, got, want)
}
```

### refatoração

refatorar significa melhorar a estrutura interna do código sem modificar seu comportamento esperado.

A refatoração também pode ser aplicada aos testes, por exemplo, extraindo verificações repetidas para funções auxiliares.

**importante:** depois de cada refatoração, execute os testes novamente para garantir que nada foi quebrado.


## alguns pacotes interessantes de Go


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
