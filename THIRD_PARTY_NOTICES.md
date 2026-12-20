# Third-Party Notices

The following third-party components are excluded from the MITNC-1.0
license in `LICENSE` and remain under their own licenses and notices:

## Google API protobuf definitions

- `rate_service/third_party/googleapis/google/api/annotations.proto`
  — retained header: `Copyright (c) 2015, Google Inc.`
- `rate_service/third_party/googleapis/google/api/http.proto`
  — retained header: `Copyright 2018 Google LLC`

Both retained headers state that the files are licensed under the Apache
License, Version 2.0. The files are unchanged. The Apache License 2.0 text
is included in `LICENSES/Apache-2.0.txt`.

## Bitnami Helm chart archives

- `helm/mbookeeping/charts/clickhouse-4.1.0.tgz`
- `helm/mbookeeping/charts/postgresql-12.12.10.tgz`
- `helm/mbookeeping/charts/redis-18.6.1.tgz`

Each archive's bundled `Chart.yaml` declares `annotations.licenses:
Apache-2.0` and Bitnami metadata (`home: https://bitnami.com`). The archives
are unchanged. The Apache License 2.0 text is included in
`LICENSES/Apache-2.0.txt`.

## External dependencies

Go modules, npm packages, container images, and other build/runtime
dependencies are not vendored here (the vendored chart archives above are
listed separately); their own licenses apply.
