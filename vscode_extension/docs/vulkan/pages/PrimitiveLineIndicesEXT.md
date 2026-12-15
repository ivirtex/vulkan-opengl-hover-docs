[**PrimitiveLineIndicesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/PrimitiveLineIndicesEXT.html) — Indices of line primitives in a mesh shader

## Description

`PrimitiveLineIndicesEXT`

Decorating a variable with the `PrimitiveLineIndicesEXT` decoration will make that variable contain the output array of vertex index values for line primitives.

### Valid Usage

- The `PrimitiveLineIndicesEXT` decoration **must** be used only within the `MeshEXT` `Execution` `Model`
- The `PrimitiveLineIndicesEXT` decoration **must** be used with the `OutputLinesEXT` `Execution` `Mode`
- The variable decorated with `PrimitiveLineIndicesEXT` **must** be declared using the `Output` `Storage` `Class`
- The variable decorated with `PrimitiveLineIndicesEXT` **must** be declared as an array of two component vector 32-bit integer values
- The index to access the array decorated with `PrimitiveLineIndicesEXT` **must** be in the range \[0, N-1], where N is the value specified by the “Primitive Count” operand of `OpSetMeshOutputsEXT`
- All index values written to the array decorated with `PrimitiveLineIndicesEXT` **must** be in the range \[0, N-1], where N is the value specified by the “Vertex Count” operand of `OpSetMeshOutputsEXT`
- The size of the array decorated with `PrimitiveLineIndicesEXT` **must** match the value specified by `OutputPrimitivesEXT`
