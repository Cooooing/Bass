## @bass/bff_game_idle-sdk-axios@0.1.0

This generator creates TypeScript/JavaScript client that utilizes [axios](https://github.com/axios/axios). The generated Node module can be used in the following environments:

Environment
* Node.js
* Webpack
* Browserify

Language level
* ES5 - you must have a Promises/A+ library installed
* ES6

Module system
* CommonJS
* ES6 module system

It can be used in both TypeScript and JavaScript. In TypeScript, the definition will be automatically resolved via `package.json`. ([Reference](https://www.typescriptlang.org/docs/handbook/declaration-files/consumption.html))

### Building

To build and compile the typescript sources to javascript use:
```
npm install
npm run build
```

### Publishing

First build the package then run `npm publish`

### Consuming

navigate to the folder of your consuming project and run one of the following commands.

_published:_

```
npm install @bass/bff_game_idle-sdk-axios@0.1.0 --save
```

_unPublished (not recommended):_

```
npm install PATH_TO_GENERATED_PACKAGE --save
```

### Documentation for API Endpoints

All URIs are relative to *http://localhost*

Class | Method | HTTP request | Description
------------ | ------------- | ------------- | -------------
*AuthService* | [**loginAccount**](docs/AuthService.md#loginaccount) | **POST** /v1/game-idle/auth/login | 
*AuthService* | [**registerAccount**](docs/AuthService.md#registeraccount) | **POST** /v1/game-idle/auth/register | 
*CharacterService* | [**createCharacter**](docs/CharacterService.md#createcharacter) | **POST** /v1/game-idle/character/create | 
*CharacterService* | [**listCharacter**](docs/CharacterService.md#listcharacter) | **POST** /v1/game-idle/character/list | 
*WebSocketService* | [**createWebSocketTicket**](docs/WebSocketService.md#createwebsocketticket) | **POST** /v1/game-idle/ws/create-ticket | 


### Documentation For Models

 - [Character](docs/Character.md)
 - [CreateCharacterReq](docs/CreateCharacterReq.md)
 - [CreateCharacterResp](docs/CreateCharacterResp.md)
 - [CreateWebSocketTicketReq](docs/CreateWebSocketTicketReq.md)
 - [CreateWebSocketTicketResp](docs/CreateWebSocketTicketResp.md)
 - [ListCharacterResp](docs/ListCharacterResp.md)
 - [LoginAccountReq](docs/LoginAccountReq.md)
 - [LoginAccountResp](docs/LoginAccountResp.md)
 - [RegisterAccountReq](docs/RegisterAccountReq.md)


<a id="documentation-for-authorization"></a>
## Documentation For Authorization

Endpoints do not require authorization.

