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
#### Change Profile Name

Endpoint: `POST /api/user/name/change/:publicKey`
- **Description:** Set the name for a user's profile identified by their public key.

- **Request:**
  - **Method:** POST
  - **URL:** `/api/user/name/change/:publicKey`
  - **Parameters:**
    - `publicKey` (Path Parameter): The public key of the user.
  - **Body:**
    ```json
    {
      "name": "NewName"
    }
    ```

- **Response:**
  - **Success:**
    - **Status Code:** 200 OK
    - **Body:**
      ```json
      {
        "NewName"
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
#### Change Profile Image

Endpoint: `POST /api/user/image/change/:publicKey`
- **Description:** Set the name for a user's profile identified by their public key.

- **Request:**
  - **Method:** POST
  - **URL:** `/api/user/image/change/:publicKey`
  - **Parameters:**
    - `publicKey` (Path Parameter): The public key of the user.
  - **Body:**
    ```json
    {
      "image": "ImageURL"
    }
    ```

- **Response:**
  - **Success:**
    - **Status Code:** 200 OK
    - **Body:**
      ```json
      {
        "ImageURL"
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
#### Open Box

Endpoint: `POST /api/user/openBox`

- **Description:** Opens a box for the user and publish open box data.

- **Request:**
  - **Method:** POST
  - **URL:** `/api/user/openBox`
  - **Body:**
    ```json
    {
      "box": "BoxAddress",
      "reward": "RewardType"
    }
    ```

- **Response:**
  - **Success:**
    - **Status Code:** 200 OK
    - **Body:**
      ```json
      {
        "message": "Successfully Published"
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
#### Save Transaction
Endpoint: `POST /api/user/saveTransaction`
- **Description:** Allows users to save transaction history. This is typically used to record information about a specific transaction, including details such as the transaction ID, associated wallet, date and time, and the rewarded amount.

- **Request:**
  - **Method:** POST
  - **URL:** `/api/user/saveTransaction`
  - **Body:**
    ```json
    {
      "transaction": "TransactionID",
      "wallet": "WalletAddress",
      "dateTime": "TransactionDateTime",
      "reward": 100
    }
    ```

- **Response:**
  - **Success:**
    - **Status Code:** 200 OK
    - **Body:**
      ```json
      {
        "message": "Transaction saved successfully"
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
- **Note:** The endpoint checks for existing transactions with the same ID and returns a conflict error (409) if found. You can choose to update existing transactions or handle this case according to your requirements.
# WebSocket

### Chat WebSocket

**Endpoint:** `GET /api/user/ws/chat`

- **Description:** Establishes a WebSocket connection for real-time chat.

### Online Players WebSocket

**Endpoint:** `GET /api/user/ws/stats`

- **Description:** Establishes a WebSocket connection to get online players' statistics.

Describe any WebSocket-related functionality and endpoints.

## Dependencies
- Fiber: Fast and expressive web framework for Go.
- Solana Go: Go library for interacting with the Solana blockchain.
- MongoDB Driver: MongoDB driver for Go.
- Redis: In-memory data structure store, used for caching.
- JWT Go: Go implementation of JSON Web Tokens.

## License
This project is licensed under the MIT License.