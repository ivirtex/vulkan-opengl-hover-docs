[**PrimitiveIndicesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/PrimitiveIndicesNV.html) — Indices of primitives in a mesh shader

## Description

`PrimitiveIndicesNV`

Decorating a variable with the `PrimitiveIndicesNV` decoration will make that variable contain the output array of vertex index values. Depending on the output primitive type declared using the execution mode, the indices are split into groups of one (`OutputPoints`), two (`OutputLinesNV`), or three (`OutputTrianglesNV`) indices and each group generates a primitive.

### Valid Usage

- The `PrimitiveIndicesNV` decoration **must** be used only within the `MeshNV` `Execution` `Model`
- The variable decorated with `PrimitiveIndicesNV` **must** be declared using the `Output` `Storage` `Class`
- The variable decorated with `PrimitiveIndicesNV` **must** be declared as an array of scalar 32-bit integer values
- All index values of the array decorated with `PrimitiveIndicesNV` **must** be in the range \[0, N-1], where N is the value specified by the `OutputVertices` `Execution` `Mode`
- If the `Execution` `Mode` is `OutputPoints`, then the array decorated with `PrimitiveIndicesNV` **must** be the size of the value specified by `OutputPrimitivesNV`
- If the `Execution` `Mode` is `OutputLinesNV`, then the array decorated with `PrimitiveIndicesNV` **must** be the size of two times the value specified by `OutputPrimitivesNV`
- If the `Execution` `Mode` is `OutputTrianglesNV`, then the array decorated with `PrimitiveIndicesNV` **must** be the size of three times the value specified by `OutputPrimitivesNV`
