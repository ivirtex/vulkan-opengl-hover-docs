[**VkRenderPassSubpassFeedbackInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassSubpassFeedbackInfoEXT.html) — Feedback about the creation of subpass

The `VkRenderPassSubpassFeedbackInfoEXT` structure is defined as:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4) and [VK\_KHR\_dynamic\_rendering\_local\_read](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering_local_read.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_EXT_subpass_merge_feedback
typedef struct VkRenderPassSubpassFeedbackInfoEXT {
    VkSubpassMergeStatusEXT    subpassMergeStatus;
    char                       description[VK_MAX_DESCRIPTION_SIZE];
    uint32_t                   postMergeIndex;
} VkRenderPassSubpassFeedbackInfoEXT;
```

## Members

- `subpassMergeStatus` is a [VkSubpassMergeStatusEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) value specifying information about whether the subpass is merged with the previous subpass and the reason why it is not merged.
- `description` is an array of [VK\_MAX\_DESCRIPTION\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_DESCRIPTION_SIZE.html) `char` containing a null-terminated UTF-8 string which provides additional details.
- `postMergeIndex` is the subpass index after the subpass merging.

## See Also

[VK\_EXT\_subpass\_merge\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_subpass_merge_feedback.html), [VkRenderPassSubpassFeedbackCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassSubpassFeedbackCreateInfoEXT.html), [VkSubpassMergeStatusEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html)
