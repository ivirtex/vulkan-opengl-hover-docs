[**VkSubpassSampleLocationsEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassSampleLocationsEXT.html) — Structure specifying the sample locations state to use for layout transitions of attachments performed after a given subpass

The `VkSubpassSampleLocationsEXT` structure is defined as:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4) and [VK\_KHR\_dynamic\_rendering\_local\_read](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering_local_read.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_EXT_sample_locations
typedef struct VkSubpassSampleLocationsEXT {
    uint32_t                    subpassIndex;
    VkSampleLocationsInfoEXT    sampleLocationsInfo;
} VkSubpassSampleLocationsEXT;
```

## Members

- `subpassIndex` is the index of the subpass for which the sample locations state is provided.
- `sampleLocationsInfo` is the sample locations state to use for the layout transition of the depth/stencil attachment away from the image layout the attachment is used with in the subpass specified in `subpassIndex`.

## Description

If the image referenced by the depth/stencil attachment used in the subpass identified by `subpassIndex` was not created with [VK\_IMAGE\_CREATE\_SAMPLE\_LOCATIONS\_COMPATIBLE\_DEPTH\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html) or if the subpass does not use a depth/stencil attachment, and [VkPhysicalDeviceSampleLocationsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSampleLocationsPropertiesEXT.html)::`variableSampleLocations` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) then the values specified in `sampleLocationsInfo` are ignored.

### Valid Usage

- `subpassIndex` **must** be less than the `subpassCount` specified in [VkRenderPassCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html) the render pass specified by [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html)::`renderPass` was created with

## See Also

[VK\_EXT\_sample\_locations](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_sample_locations.html), [VkRenderPassSampleLocationsBeginInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassSampleLocationsBeginInfoEXT.html), [VkSampleLocationsInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleLocationsInfoEXT.html)
