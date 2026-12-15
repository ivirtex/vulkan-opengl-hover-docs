[**vkCmdBindResourceHeapEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindResourceHeapEXT.html) — Binds a resource heap to a command buffer

To bind a resource heap to a command buffer, call:

```c
// Provided by VK_EXT_descriptor_heap
void vkCmdBindResourceHeapEXT(
    VkCommandBuffer commandBuffer,
    const VkBindHeapInfoEXT* pBindInfo);
```

## Parameters

- `commandBuffer` is the command buffer that the resource heap will be bound to.
- `pBindInfo` is a [VkBindHeapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindHeapInfoEXT.html) specifying the device address range used for the heap and any implementation reservations.

## Description

Addresses in the range defined by `pBindInfo->heapRange` are bound as the resource heap. The application **can** access resources and data through this heap anywhere except for the reserved range specified by `pBindInfo->reservedRangeOffset`. Addresses in the range [`pBindInfo->reservedRangeOffset`, `pBindInfo->reservedRangeOffset` + `pBindInfo->reservedRangeSize`) are reserved for the implementation and **must** not be accessed by the application at any time from when this command is recorded until there are no command buffers with that range bound.

The reserved range is bound to the command buffer until it has been reset.

Shaders executed by commands recorded after this command **can** use the specified resource heap to access resources. `pBindInfo->heapRange.address` will be available to shaders to access resources through the `ResourceHeapEXT` `BuiltIn` or via [shader bindings](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptorheaps-bindings).

When `vkCmdBindResourceHeapEXT` is recorded, it [immediately invalidates all non-heap descriptor state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptorheaps-invalidate-sets). Similarly, recording any non-heap descriptor state commands immediately invalidates state set by this command.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindResourceHeapEXT.html#_description)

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

vkCmdBindResourceHeapEXT is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VkBindHeapInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindHeapInfoEXT.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
