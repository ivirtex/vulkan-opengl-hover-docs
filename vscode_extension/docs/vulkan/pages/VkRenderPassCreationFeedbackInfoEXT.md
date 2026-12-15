[**VkRenderPassCreationFeedbackInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreationFeedbackInfoEXT.html) — Feedback about the creation of a render pass

The `VkRenderPassCreationFeedbackInfoEXT` structure is defined as:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4) and [VK\_KHR\_dynamic\_rendering\_local\_read](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering_local_read.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_EXT_subpass_merge_feedback
typedef struct VkRenderPassCreationFeedbackInfoEXT {
    uint32_t    postMergeSubpassCount;
} VkRenderPassCreationFeedbackInfoEXT;
```

## Members

- `postMergeSubpassCount` is the subpass count after merge.

## See Also

[VK\_EXT\_subpass\_merge\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_subpass_merge_feedback.html), [VkRenderPassCreationFeedbackCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreationFeedbackCreateInfoEXT.html)
