[**VertexIndex**](https://docs.vulkan.org/refpages/latest/refpages/source/VertexIndex.html) — Vertex index of a shader invocation

## Description

`VertexIndex`

Decorating a variable with the `VertexIndex` built-in decoration will make that variable contain the index of the vertex that is being processed by the current vertex shader invocation. For non-indexed draws, this variable begins at the `firstVertex` parameter to [vkCmdDraw](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDraw.html) or the `firstVertex` member of a structure consumed by [vkCmdDrawIndirect](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndirect.html) and increments by one for each vertex in the draw. For indexed draws, its value is the content of the index buffer for the vertex plus the `vertexOffset` parameter to [vkCmdDrawIndexed](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexed.html) or the `vertexOffset` member of the structure consumed by [vkCmdDrawIndexedIndirect](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexedIndirect.html).

> `VertexIndex` starts at the same starting value for each instance.

### Valid Usage

- The `VertexIndex` decoration **must** be used only within the `Vertex` `Execution` `Model`
- The variable decorated with `VertexIndex` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `VertexIndex` **must** be declared as a scalar 32-bit integer value
