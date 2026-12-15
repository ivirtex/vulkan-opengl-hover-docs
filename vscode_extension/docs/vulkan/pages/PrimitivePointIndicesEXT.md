[**PrimitivePointIndicesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/PrimitivePointIndicesEXT.html) — Indices of point primitives in a mesh shader

## Description

`PrimitivePointIndicesEXT`

Decorating a variable with the `PrimitivePointIndicesEXT` decoration will make that variable contain the output array of vertex index values for point primitives.

### Valid Usage

- The `PrimitivePointIndicesEXT` decoration **must** be used only within the `MeshEXT` `Execution` `Model`
- The `PrimitivePointIndicesEXT` decoration **must** be used with the `OutputPoints` `Execution` `Mode`
- The variable decorated with `PrimitivePointIndicesEXT` **must** be declared using the `Output` `Storage` `Class`
- The variable decorated with `PrimitivePointIndicesEXT` **must** be declared as an array of scalar 32-bit integer values
- The index to access the array decorated with `PrimitivePointIndicesEXT` **must** be in the range \[0, N-1], where N is the value specified by the “Primitive Count” operand of `OpSetMeshOutputsEXT`
- All index values written to the array decorated with `PrimitivePointIndicesEXT` **must** be in the range \[0, N-1], where N is the value specified by the “Vertex Count” operand of `OpSetMeshOutputsEXT`
- The size of the array decorated with `PrimitivePointIndicesEXT` **must** match the value specified by `OutputPrimitivesEXT`
