[**InstanceIndex**](https://docs.vulkan.org/refpages/latest/refpages/source/InstanceIndex.html) — Index of an instance

## Description

`InstanceIndex`

Decorating a variable in a vertex shader with the `InstanceIndex` built-in decoration will make that variable contain the index of the instance that is being processed by the current vertex shader invocation. `InstanceIndex` begins at the `firstInstance` parameter to [vkCmdDraw](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDraw.html) or [vkCmdDrawIndexed](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexed.html) or at the `firstInstance` member of a structure consumed by [vkCmdDrawIndirect](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndirect.html) or [vkCmdDrawIndexedIndirect](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexedIndirect.html).

### Valid Usage

- The `InstanceIndex` decoration **must** be used only within the `Vertex` `Execution` `Model`
- The variable decorated with `InstanceIndex` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `InstanceIndex` **must** be declared as a scalar 32-bit integer value
