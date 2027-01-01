# The six bugs

| | Bug | Cause | Found in chapter |
|---|---|---|---|
| 1 | Each visit to a parcel's page adds its events again | `show` inserts them without looking, and the table has no unique index | 41 |
| 2 | If the database fails after the courier has accepted a parcel, the shop never hears about it | `create` ignores the error of `INSERT` | 42 |
| 3 | The list of late parcels is open to everybody | `late` doesn't call `allowed` | 44 |
| 4 | A name can contain HTML, and even a script | Pages are written with `Fprintf` | 45 |
| 5 | Near midnight, the list of late parcels is wrong by a day | `Truncate(24 * time.Hour)` cuts at midnight in UTC, and not in Bandung | 47 |
| 6 | The page says "Printed" when the printer has failed | `printLabel` ignores the error of `Run` | 48 |
