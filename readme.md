# ERD E-Wallet

```bash
## ENTITAS
1. USER
2. WALLET
3. TRANSAKSI
4. TOPUP
5. TRANSFER
6. PAYMENT
```

```bash
## KARDINALITAS
1. USER 1:1 WALLET
2. WALLET 1:M TRANSAKSI
3. TRANSAKSI 1:1/0 TOPUP
4. TRANSAKSI 1:1/0 TRANSFER
5. TRANSAKSI 1:1/0 PAYMENT
```

```bash
# DIAGRAM ERD
```

```mermaid
erDiagram

USER{
    int Id PK
    string name
    int NIK
    string gender
    string email
    string password
    int no_hp
    string addres
}

WALLET{
    int Id PK
    float64 saldo
    int Id_USER FK
}

TRANSAKSI{
    int Id PK
    int Id_WALLET_pengirim FK    
    int Id_WALLET_penerima FK  
    float64 nominal
    date tgl  
    int Id_WALLET FK
}

TOPUP{
    int Id PK
    float64 nominal
    string metode
    date tgl
    int Id_transaksi FK
}

TRANSFER{
    int Id PK
    int Id_WALLET_pengirim FK    
    int Id_WALLET_penerima FK
    float64 nominal
    date tgl
    int  Id_TRANSAKSI FK
}

PAYMENT{
    int Id PK
    string merchant
    float64 nominal
    date tgl
    int  Id_TRANSAKSI FK
}

USER ||--|| WALLET : MEMILIKI
WALLET ||--o{ TRANSAKSI : MENCATAT
TRANSAKSI ||--o| TOPUP : TOPUP
TRANSAKSI ||--o| TRANSFER : TRANSFER
TRANSAKSI ||--o| PAYMENT : PAYMENT
```