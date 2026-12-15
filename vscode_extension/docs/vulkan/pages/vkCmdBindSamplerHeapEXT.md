[**vkCmdBindSamplerHeapEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindSamplerHeapEXT.html) — Binds a sampler heap to a command buffer

To bind a sampler heap to a command buffer, call:

```c
// Provided by VK_EXT_descriptor_heap
void vkCmdBindSamplerHeapEXT(
    VkCommandBuffer commandBuffer,
    const VkBindHeapInfoEXT* pBindInfo);
```

## Parameters

- `commandBuffer` is the command buffer that the sampler heap will be bound to.
- `pBindInfo` is a [VkBindHeapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindHeapInfoEXT.html) specifying the device address range used for the heap and any implementation reservations.

## Description

Addresses in the range defined by `pBindInfo->heapRange` are bound as the sampler heap. The application **can** access samplers and data through this heap anywhere except for the reserved range specified by `pBindInfo->reservedRangeOffset`. Addresses in the range [`pBindInfo->reservedRangeOffset`, `pBindInfo->reservedRangeOffset` + `pBindInfo->reservedRangeSize`) are reserved for the implementation and **must** not be accessed by the application at any time from when this command is recorded until there are no command buffers with that range bound.

The reserved range is bound to the command buffer until it has been reset.

> Implementations may require a larger sampler heap reservation to store embedded sampler descriptors when used in a mapping, as advertised by [`minSamplerHeapReservedRangeWithEmbedded`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-minSamplerHeapReservedRangeWithEmbedded).

Shaders executed by commands recorded after this command **can** use the specified sampler heap to access resources. `pBindInfo->heapRange.address` will be available to shaders to access samplers and data through the `SamplerHeapEXT` `BuiltIn` or via [shader bindings](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptorheaps-bindings).

When `vkCmdBindSamplerHeapEXT` is recorded, it [immediately invalidates all non-heap descriptor state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptorheaps-invalidate-sets). Similarly, recording any non-heap descriptor state commands immediately invalidates state set by this command.

### Valid Usage

- The sum of `pBindInfo->reservedRangeOffset` and `pBindInfo->reservedRangeSize` **must** be less than or equal to `pBindInfo->heapRange.size`
- `pBindInfo->reservedRangeSize` **must** be greater than or equal to [`minSamplerHeapReservedRange`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-minSamplerHeapReservedRange)
- `pBindInfo->heapRange.size` **must** be less than or equal to [`maxSamplerHeapSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxSamplerHeapSize)
- `pBindInfo->heapRange.address` **must** be a multiple of [`samplerHeapAlignment`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-samplerHeapAlignment)
- `pBindInfo->reservedRangeOffset` **must** be a multiple of [`samplerDescriptorAlignment`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-samplerDescriptorAlignment)
- Memory bound to addresses in the range \[`pBindInfo->heapRange.address` + `pBindInfo->reservedRangeOffset`, `pBindInfo->heapRange.address` + `pBindInfo->reservedRangeOffset` + `pBindInfo->reservedRangeSize`) **must** not be [bound to any other command buffer as a reserved range](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptorheaps-reservedranges) for any heap unless the reserved range matches exactly and it is the same heap type
- `heapRange` **must** be a device address range allocated to the application from a buffer created with the [VK\_BUFFER\_USAGE\_DESCRIPTOR\_HEAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html) usage flag set
- If `commandBuffer` is a secondary command buffer, it **must** have begun with [VkCommandBufferInheritanceDescriptorHeapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceDescriptorHeapInfoEXT.html)::`pSamplerHeapBindInfo` equal to `NULL`

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT, VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdBindSamplerHeapEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkBindHeapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindHeapInfoEXT.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
