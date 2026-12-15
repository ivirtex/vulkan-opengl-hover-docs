[**VkSubpassEndInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassEndInfo.html) — Structure specifying subpass end information

The `VkSubpassEndInfo` structure is defined as:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_VERSION_1_2
typedef struct VkSubpassEndInfo {
    VkStructureType    sType;
    const void*        pNext;
} VkSubpassEndInfo;
```

```c
// Provided by VK_KHR_create_renderpass2
// Equivalent to VkSubpassEndInfo
typedef VkSubpassEndInfo VkSubpassEndInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## See Also

[VK\_KHR\_create\_renderpass2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_create_renderpass2.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdEndRenderPass2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRenderPass2.html), [vkCmdEndRenderPass2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRenderPass2.html), [vkCmdNextSubpass2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdNextSubpass2.html), [vkCmdNextSubpass2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdNextSubpass2.html)
