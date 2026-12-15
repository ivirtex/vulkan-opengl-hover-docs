[**VkSubpassBeginInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassBeginInfo.html) — Structure specifying subpass begin information

The `VkSubpassBeginInfo` structure is defined as:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_VERSION_1_2
typedef struct VkSubpassBeginInfo {
    VkStructureType      sType;
    const void*          pNext;
    VkSubpassContents    contents;
} VkSubpassBeginInfo;
```

```c
// Provided by VK_KHR_create_renderpass2
// Equivalent to VkSubpassBeginInfo
typedef VkSubpassBeginInfo VkSubpassBeginInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `contents` is a [VkSubpassContents](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassContents.html) value specifying how the commands in the next subpass will be provided.

### Valid Usage

- If `contents` is [VK\_SUBPASS\_CONTENTS\_INLINE\_AND\_SECONDARY\_COMMAND\_BUFFERS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassContents.html), then at least one of the following features **must** be enabled:

  - [`maintenance7`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance7)
  - [`nestedCommandBuffer`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-nestedCommandBuffer)

## See Also

[VK\_KHR\_create\_renderpass2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_create_renderpass2.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSubpassContents](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassContents.html), [vkCmdBeginRenderPass2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRenderPass2.html), [vkCmdBeginRenderPass2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRenderPass2.html), [vkCmdNextSubpass2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdNextSubpass2.html), [vkCmdNextSubpass2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdNextSubpass2.html)
