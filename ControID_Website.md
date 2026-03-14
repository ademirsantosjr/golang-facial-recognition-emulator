# Some documentation topics

## Objects List
The list below defines some differents types of resources that it can be utilizing using the API and also supports methods to insert, update, search and destroy a log of them.

### `users`
Represent an user:

| Campo | Tipo | Descrição |
| :--- | :--- | :--- |
| **id** | int 64 | Identificador único de um usuário (obrigatório). |
| **registration** | string | Texto representando a matrícula de um usuário (obrigatório). |
| **name** | string | Texto contendo o nome de um usuário (obrigatório). |
| **password** | string | String que representa a senha do usuário após o processo de Hash (para definir esse parâmetro não se deve usar o texto simples digitado pelo usuário deve-se gerar seu Hash através do comando `user_hash_password`. Da mesma forma, a aquisição desse parâmetro através do comando `load_objects` retorna a senha após o Hash). |
| **salt** | string | String representando o Salt usado para calcular o Hash da senha do usuário. |
| **user_type_id** | int | Inteiro que representa o tipo de usuário cadastrado. Para um usuário do tipo Visitante, este campo é definido como 1; para o tipo Usuário, o campo não possui valor definido (nulo). |
| **begin_time** | int | Inteiro representando a partir de que data e hora (Unix timestamp) o usuário é válido. Se este campo for definido com valor igual a 0 a verificação não é feita. Já para um valor maior que 0, qualquer que seja o tipo de usuário, após a data informada será um usuário válido. |
| **end_time** | int | Inteiro representando até que data e hora (Unix timestamp) o usuário é válido. Se este campo for definido com valor igual a 0 a verificação não é feita. Já para um valor maior que 0, qualquer que seja o tipo de usuário, após a sua expiração ocorrerá a exclusão das credenciais como explicado em Suporte a visitantes. |
| **image_timestamp** | int | Inteiro representando a data e hora (Unix timestamp) em que a imagem do usuário foi cadastrada. Se o valor do campo for 0, o usuário não possui imagens cadastradas. |
| **last_access** | int | Inteiro representando a data e hora (Unix timestamp) do último acesso feito pelo usuário. Se o valor deste campo for 0 o usuário ainda não fez seu primeiro acesso. |

### The Rest of The Documentation

Access link: [ControlID Documentation](https://www.controlid.com.br/docs/access-api-pt/objetos/lista-de-objetos/)