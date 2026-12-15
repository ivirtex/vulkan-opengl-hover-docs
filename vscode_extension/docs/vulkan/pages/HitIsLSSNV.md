[**HitIsLSSNV**](https://docs.vulkan.org/refpages/latest/refpages/source/HitIsLSSNV.html) — Indicates if a LSS primitive was hit

## Description

`HitIsLSSNV`

A variable decorated with the `HitIsLSSNV` decoration will contain a non-zero value if the current ray hit an LSS primitive or zero otherwise.

### Valid Usage

- The `HitIsLSSNV` decoration **must** be used only within the `AnyHitKHR`, or `ClosestHitKHR` `Execution` `Model`
- The variable decorated with `HitIsLSSNV` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `HitIsLSSNV` **must** be declared as a boolean value
