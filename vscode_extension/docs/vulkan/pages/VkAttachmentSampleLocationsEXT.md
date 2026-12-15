[**VkAttachmentSampleLocationsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentSampleLocationsEXT.html) — Structure specifying the sample locations state to use in the initial layout transition of attachments

The `VkAttachmentSampleLocationsEXT` structure is defined as:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4) and [VK\_KHR\_dynamic\_rendering\_local\_read](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering_local_read.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_EXT_sample_locations
typedef struct VkAttachmentSampleLocationsEXT {
    uint32_t                    attachmentIndex;
    VkSampleLocationsInfoEXT    sampleLocationsInfo;
} VkAttachmentSampleLocationsEXT;
```

## Members

- `attachmentIndex` is the index of the attachment for which the sample locations state is provided.
- `sampleLocationsInfo` is the sample locations state to use for the layout transition of the given attachment from the initial layout of the attachment to the image layout specified for the attachment in the first subpass using it.

## Description

If the image referenced by the framebuffer attachment at index `attachmentIndex` was not created with [VK\_IMAGE\_CREATE\_SAMPLE\_LOCATIONS\_COMPATIBLE\_DEPTH\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) then the values specified in `sampleLocationsInfo` are ignored.

### Valid Usage

- `attachmentIndex` **must** be less than the `attachmentCount` specified in [VkRenderPassCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html) the render pass specified by [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html)::`renderPass` was created with

## See Also

[VK\_EXT\_sample\_locations](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_sample_locations.html), [VkRenderPassSampleLocationsBeginInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassSampleLocationsBeginInfoEXT.html), [VkSampleLocationsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleLocationsInfoEXT.html)
