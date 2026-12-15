[**vkGetCommandBufferInternalHandleNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetCommandBufferInternalHandleNV.html) — Get an internal handle for a command buffer

To obtain an internal handle for a command buffer, call:

```c
// Provided by VK_NV_internal_handle
void vkGetCommandBufferInternalHandleNV(
    VkCommandBuffer commandBuffer,
    VkInternalHandleNV* pHandle);
```

## Parameters

- `commandBuffer` is the command buffer to query.
- `pHandle` is a pointer to a [VkInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalHandleNV.html) value in which the internal handle is returned.

## Description

Both primary and secondary command buffers **can** be queried. A command buffer **can** be queried in any state, including:

- The [initial state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle) (after allocation or reset)
- The [recording state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle) (between [vkBeginCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/vkBeginCommandBuffer.html) and [vkEndCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/vkEndCommandBuffer.html))
- The [executable state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle) (after recording has completed)
- The [pending state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle) (after submission)

## See Also

[VK\_NV\_internal\_handle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_internal_handle.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalHandleNV.html)
