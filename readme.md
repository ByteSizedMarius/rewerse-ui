![Screenshot](ui.png)

# rewerse-ui

Local webapp for browsing REWE market discounts. Built on [rewerse-engineering](https://github.com/ByteSizedMarius/rewerse-engineering).

> This was vibe coded. Do not host it publicly.

```bash
go build -o rewerse-ui.exe .
```

Requires mTLS certificates to communicate with the REWE API. See [docs](https://github.com/ByteSizedMarius/rewerse-engineering/tree/main/docs) for how to obtain them, then run with `rewerse-ui -cert certificate.pem -key private.key`.
