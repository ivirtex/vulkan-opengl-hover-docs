[**VkSubpassMergeStatusEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) — Specify a subpass merging status

Possible values of [VkRenderPassSubpassFeedbackInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassSubpassFeedbackInfoEXT.html)::`subpassMergeStatus` are:

```c
// Provided by VK_EXT_subpass_merge_feedback
typedef enum VkSubpassMergeStatusEXT {
    VK_SUBPASS_MERGE_STATUS_MERGED_EXT = 0,
    VK_SUBPASS_MERGE_STATUS_DISALLOWED_EXT = 1,
    VK_SUBPASS_MERGE_STATUS_NOT_MERGED_SIDE_EFFECTS_EXT = 2,
    VK_SUBPASS_MERGE_STATUS_NOT_MERGED_SAMPLES_MISMATCH_EXT = 3,
    VK_SUBPASS_MERGE_STATUS_NOT_MERGED_VIEWS_MISMATCH_EXT = 4,
    VK_SUBPASS_MERGE_STATUS_NOT_MERGED_ALIASING_EXT = 5,
    VK_SUBPASS_MERGE_STATUS_NOT_MERGED_DEPENDENCIES_EXT = 6,
    VK_SUBPASS_MERGE_STATUS_NOT_MERGED_INCOMPATIBLE_INPUT_ATTACHMENT_EXT = 7,
    VK_SUBPASS_MERGE_STATUS_NOT_MERGED_TOO_MANY_ATTACHMENTS_EXT = 8,
    VK_SUBPASS_MERGE_STATUS_NOT_MERGED_INSUFFICIENT_STORAGE_EXT = 9,
    VK_SUBPASS_MERGE_STATUS_NOT_MERGED_DEPTH_STENCIL_COUNT_EXT = 10,
    VK_SUBPASS_MERGE_STATUS_NOT_MERGED_RESOLVE_ATTACHMENT_REUSE_EXT = 11,
    VK_SUBPASS_MERGE_STATUS_NOT_MERGED_SINGLE_SUBPASS_EXT = 12,
    VK_SUBPASS_MERGE_STATUS_NOT_MERGED_UNSPECIFIED_EXT = 13,
} VkSubpassMergeStatusEXT;
```

## Description

- [VK\_SUBPASS\_MERGE\_STATUS\_MERGED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) specifies that the subpass is merged with a previous subpass.
- [VK\_SUBPASS\_MERGE\_STATUS\_DISALLOWED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) specifies that the subpass is not merged because merging was disabled using [VkRenderPassCreationControlEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreationControlEXT.html). If the render pass does not allow subpass merging, then all subpass statuses are set to this value. If a subpass description does not allow subpass merging, then only that subpass’s status is set to this value.
- [VK\_SUBPASS\_MERGE\_STATUS\_NOT\_MERGED\_SIDE\_EFFECTS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) specifies that the subpass is not merged because it contains side effects.
- [VK\_SUBPASS\_MERGE\_STATUS\_NOT\_MERGED\_SAMPLES\_MISMATCH\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) specifies that the subpass is not merged because sample count is not compatible with the previous subpass.
- [VK\_SUBPASS\_MERGE\_STATUS\_NOT\_MERGED\_VIEWS\_MISMATCH\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) specifies that the subpass is not merged because view masks do not match with previous subpass.
- [VK\_SUBPASS\_MERGE\_STATUS\_NOT\_MERGED\_ALIASING\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) specifies that the subpass is not merged because of attachments aliasing between them.
- [VK\_SUBPASS\_MERGE\_STATUS\_NOT\_MERGED\_DEPENDENCIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) specifies that the subpass is not merged because subpass dependencies do not allow merging.
- [VK\_SUBPASS\_MERGE\_STATUS\_NOT\_MERGED\_INCOMPATIBLE\_INPUT\_ATTACHMENT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) specifies that the subpass is not merged because input attachment is not a color attachment from previous subpass or the formats are incompatible.
- [VK\_SUBPASS\_MERGE\_STATUS\_NOT\_MERGED\_TOO\_MANY\_ATTACHMENTS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) specifies that the subpass is not merged because of too many attachments.
- [VK\_SUBPASS\_MERGE\_STATUS\_NOT\_MERGED\_INSUFFICIENT\_STORAGE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) specifies that the subpass is not merged because of insufficient memory.
- [VK\_SUBPASS\_MERGE\_STATUS\_NOT\_MERGED\_DEPTH\_STENCIL\_COUNT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) specifies that the subpass is not merged because of too many depth/stencil attachments.
- [VK\_SUBPASS\_MERGE\_STATUS\_NOT\_MERGED\_RESOLVE\_ATTACHMENT\_REUSE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) specifies that the subpass is not merged because a resolve attachment is reused as an input attachment in a subsequent subpass.
- [VK\_SUBPASS\_MERGE\_STATUS\_NOT\_MERGED\_SINGLE\_SUBPASS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) specifies that the subpass is not merged because the render pass has only one subpass.
- [VK\_SUBPASS\_MERGE\_STATUS\_NOT\_MERGED\_UNSPECIFIED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) specifies that the subpass is not merged for unspecified reasons. Implementations **should** return this value when no other [VkSubpassMergeStatusEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassMergeStatusEXT.html) value is appropriate.

## See Also

[VK\_EXT\_subpass\_merge\_feedback](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_subpass_merge_feedback.html), [VkRenderPassSubpassFeedbackInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassSubpassFeedbackInfoEXT.html)
