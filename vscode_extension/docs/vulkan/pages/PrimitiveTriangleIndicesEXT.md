[**PrimitiveTriangleIndicesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/PrimitiveTriangleIndicesEXT.html) — Indices of triangle primitives in a mesh shader

## Description

`PrimitiveTriangleIndicesEXT`

Decorating a variable with the `PrimitiveTriangleIndicesEXT` decoration will make that variable contain the output array of vertex index values for triangle primitives.

### Valid Usage

- The `PrimitiveTriangleIndicesEXT` decoration **must** be used only within the `MeshEXT` `Execution` `Model`
- The `PrimitiveTriangleIndicesEXT` decoration **must** be used with the `OutputTrianglesEXT` `Execution` `Mode`
- The variable decorated with `PrimitiveTriangleIndicesEXT` **must** be declared using the `Output` `Storage` `Class`
- The variable decorated with `PrimitiveTriangleIndicesEXT` **must** be declared as an array of three component vector 32-bit integer values
- The index to access the array decorated with `PrimitiveTriangleIndicesEXT` **must** be in the range \[0, N-1], where N is the value specified by the “Primitive Count” operand of `OpSetMeshOutputsEXT`
- All index values written to the array decorated with `PrimitiveTriangleIndicesEXT` **must** be in the range \[0, N-1], where N is the value specified by the “Vertex Count” operand of `OpSetMeshOutputsEXT`
- The size of the array decorated with `PrimitiveTriangleIndicesEXT` **must** match the value specified by `OutputPrimitivesEXT`
