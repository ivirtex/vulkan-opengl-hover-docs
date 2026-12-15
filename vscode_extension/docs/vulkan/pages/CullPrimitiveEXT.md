[**CullPrimitiveEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/CullPrimitiveEXT.html) — Application-specified culling state per primitive

## Description

`CullPrimitiveEXT`

Decorating a variable with the `CullPrimitiveEXT` built-in decoration will make that variable contain the culling state of output primitives. If the per-primitive boolean value is `true`, the primitive will be culled, if it is `false` it will not be culled.

### Valid Usage

- The `CullPrimitiveEXT` decoration **must** be used only within the `MeshEXT` `Execution` `Model`
- The variable decorated with `CullPrimitiveEXT` **must** be declared using the `Output` `Storage` `Class`
- `CullPrimitiveEXT` **must** decorate a scalar boolean member of a structure decorated as `Block`, or decorate a variable of type `OpTypeArray` of boolean values
- If `CullPrimitiveEXT` is declared as an array of boolean values, the size of the array **must** match the value specified by `OutputPrimitivesEXT`
- If `CullPrimitiveEXT` decorates a member of a structure, the variable declaration of the containing `Block` type **must** have an array size that matches the value specified by `OutputPrimitivesEXT`
- There must be only one declaration of the `CullPrimitiveEXT` associated with an entry point’s interface
- The variable decorated with `CullPrimitiveEXT` within the `MeshEXT` `Execution` `Model` **must** also be decorated with the `PerPrimitiveEXT` decoration
