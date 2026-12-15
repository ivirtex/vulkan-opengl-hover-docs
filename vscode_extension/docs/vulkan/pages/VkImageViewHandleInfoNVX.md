[**VkImageViewHandleInfoNVX**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewHandleInfoNVX.html) — Structure specifying the image view for handle queries

The `VkImageViewHandleInfoNVX` structure is defined as:

```c
// Provided by VK_NVX_image_view_handle
typedef struct VkImageViewHandleInfoNVX {
    VkStructureType sType;
    const void* pNext;
    VkImageView imageView;
    VkDescriptorType descriptorType;
    VkSampler sampler;
} VkImageViewHandleInfoNVX;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `imageView` is the image view to query.
- `descriptorType` is the type of descriptor for which to query a handle.
- `sampler` is the sampler to combine with the image view when generating the handle.

### Valid Usage

- `descriptorType` **must** be [VK\_DESCRIPTOR\_TYPE\_SAMPLED\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VK\_DESCRIPTOR\_TYPE\_STORAGE\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), or [VK\_DESCRIPTOR\_TYPE\_COMBINED\_IMAGE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
- `sampler` **must** be a valid [VkSampler](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampler.html) if `descriptorType` is [VK\_DESCRIPTOR\_TYPE\_COMBINED\_IMAGE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
- If descriptorType is [VK\_DESCRIPTOR\_TYPE\_SAMPLED\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) or [VK\_DESCRIPTOR\_TYPE\_COMBINED\_IMAGE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), the image that `imageView` was created from **must** have been created with the [VK\_IMAGE\_USAGE\_SAMPLED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) usage flag set
- If descriptorType is [VK\_DESCRIPTOR\_TYPE\_STORAGE\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), the image that `imageView` was created from **must** have been created with the [VK\_IMAGE\_USAGE\_STORAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) usage flag set

## See Also

[VK\_NVX\_image\_view\_handle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NVX_image_view_handle.html), [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html), [VkSampler](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampler.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetImageViewHandle64NVX](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageViewHandle64NVX.html), [vkGetImageViewHandleNVX](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageViewHandleNVX.html)
