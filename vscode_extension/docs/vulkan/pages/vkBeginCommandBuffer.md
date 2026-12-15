[**vkBeginCommandBuffer**](https://docs.vulkan.org/refpages/latest/refpages/source/vkBeginCommandBuffer.html) — Start recording a command buffer

To begin recording a command buffer, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkBeginCommandBuffer(
    VkCommandBuffer commandBuffer,
    const VkCommandBufferBeginInfo* pBeginInfo);
```

## Parameters

- `commandBuffer` is the handle of the command buffer which is to be put in the recording state.
- `pBeginInfo` is a pointer to a [VkCommandBufferBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferBeginInfo.html) structure defining additional information about how the command buffer begins recording.

### Valid Usage

- `commandBuffer` **must** not be in the [pending state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle)
- If `commandBuffer` was allocated from a [VkCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPool.html) which did not have the [VK\_COMMAND\_POOL\_CREATE\_RESET\_COMMAND\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolCreateFlagBits.html) flag set, `commandBuffer` **must** be in the [initial state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle)
- If `commandBuffer` is a secondary command buffer, the `pInheritanceInfo` member of `pBeginInfo` **must** be a valid `VkCommandBufferInheritanceInfo` structure
- If `commandBuffer` is a secondary command buffer and either the `occlusionQueryEnable` member of the `pInheritanceInfo` member of `pBeginInfo` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), or the [`occlusionQueryPrecise`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-occlusionQueryPrecise) feature is not enabled, then `pBeginInfo->pInheritanceInfo->queryFlags` **must** not contain [VK\_QUERY\_CONTROL\_PRECISE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryControlFlagBits.html)
- If `commandBuffer` is a primary command buffer, then `pBeginInfo->flags` **must** not set both the [VK\_COMMAND\_BUFFER\_USAGE\_ONE\_TIME\_SUBMIT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferUsageFlagBits.html) and the [VK\_COMMAND\_BUFFER\_USAGE\_SIMULTANEOUS\_USE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferUsageFlagBits.html) flags

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkCommandBufferBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferBeginInfo.html)
