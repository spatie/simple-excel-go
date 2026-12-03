# Changelog

## v0.1.1

- Copy values from replacement read backends before formatting and yielding headerless rows, so reused backend buffers do not overwrite retained rows.
- Document backend slice ownership and add regression coverage.

## 0.1.0

- Initial Go port of Simple Excel with CSV, XLSX and ODS readers and writers.
- Ordered rows, repeatable iterators, header and value transformations, sheet selection, skip and take.
- Native XLSX layout, native ODS styles, replaceable engines and output streams.
- PHP fixtures, cross-format tests and documentation adapted from the PHP usage guide.
