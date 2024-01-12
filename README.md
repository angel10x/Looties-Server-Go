# LOOTIEBE BACKEND

[![Go Version](https://img.shields.io/badge/go-v1.18-blue)](https://golang.org/)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)

## Table of Contents

- [Introduction](#introduction)
- [Features](#features)
- [Installation](#installation)
- [Usage](#usage)
- [API Endpoints](#api-endpoints)
- [Dependencies](#dependencies)
- [License](#license)

## Introduction

This project is a Golang-based backend server that handles user authentication, user profiles, and other features on Loot box Game - "LOOTIE"

## Features

- User signup and signin functionality.
- WebSocket support (if applicable).
- Other notable features.

## Installation

1. Clone the repository:

   ```bash
   git clone https://github.com/your-username/backend.git
   cd backend
2. Install dependencies:
    ```bash
   go mod download
3. Build the project:   
    ```bash
   go build
4. Run the executable:   
    ```
   ./backend
## Usage
To use this project, follow these steps:
- Customize configuration files if needed.
- Run the executable.
- Access the provided API endpoints for user authentication and profile management.

## API Endpoints

### User Controller

#### Signup

Endpoint: `POST /api/user/signup/:publicKey`

- **Description:** Registers a new user with the provided public key.

- **Request:**
  - **Method:** POST
  - **URL:** `/api/user/signup/:publicKey`
  - **Parameters:**
    - `publicKey` (Path Parameter): The public key of the user to register.

- **Response:**
  - **Success:**
    - **Status Code:** 200 OK
    - **Body:**
      ```json
      {
        "nonce": "generated-nonce"
      }
      ```
  - **Error:**
    - **Status Code:** 4xx or 5xx
    - **Body:**
      ```json
      {
        "message": "Error message"
      }
      ```

#### Signin

Endpoint: `POST /api/user/signin/:publicKey`

- **Description:** Logs in a user with the provided public key and signature.

- **Request:**
  - **Method:** POST
  - **URL:** `/api/user/signin/:publicKey`
  - **Parameters:**
    - `publicKey` (Path Parameter): The public key of the user to sign in.
  - **Body:**
    ```json
    {
      "signature": "user-signature"
    }
    ```

- **Response:**
  - **Success:**
    - **Status Code:** 200 OK
    - **Body:**
      ```json
      {
        "token": "generated-jwt-token"
      }
      ```
  - **Error:**
    - **Status Code:** 4xx or 5xx
    - **Body:**
      ```json
      {
        "message": "Error message"
      }
      ```
#### Update Box Database From Smart Contract

Endpoint: `POST /api/user/fetchAllBox`

- **Description:** Logs in a user with the provided public key and signature.

- **Request:**
  - **Method:** POST
  - **URL:** `/api/user/fetchAllBox`


- **Response:**
  - **Success:**
    - **Status Code:** 200 OK
    - **Body:**
      ```json
      {
        "message": "Successfully Fetched"
      }
      ```
  - **Error:**
    - **Status Code:** 4xx or 5xx
    - **Body:**
      ```json
      {
        "message": "Error message"
      }
      ```
#### Get All Boxes

Endpoint: `POST /api/user/getAllBox`

- **Description:** Logs in a user with the provided public key and signature.

- **Request:**
  - **Method:** POST
  - **URL:** `/api/user/getAllBox`


- **Response:**
  - **Success:**
    - **Status Code:** 200 OK
    - **Body:**
      ```json
      [
        {
            // Box Info        
            ...
            "name": "Box Name",
            "description": "Box description",
            "imageUrl": "Image URL",
            "priceInSol": SolPrice,
            ...
        },
        {
            // Box Info        
            ...
            "name": "Box Name",
            "description": "Box description",
            "imageUrl": "Image URL",
            "priceInSol": SolPrice,
            ...
        },
      ]      
    
      ```
  - **Error:**
    - **Status Code:** 4xx or 5xx
    - **Body:**
      ```json
      {
        "message": "Error message"
      }
      ```

      
### WebSocket (if applicable)

Describe any WebSocket-related functionality and endpoints.

## Dependencies
- Fiber: Fast and expressive web framework for Go.
- Solana Go: Go library for interacting with the Solana blockchain.
- MongoDB Driver: MongoDB driver for Go.
- Redis: In-memory data structure store, used for caching.
- JWT Go: Go implementation of JSON Web Tokens.

## License
This project is licensed under the MIT License.