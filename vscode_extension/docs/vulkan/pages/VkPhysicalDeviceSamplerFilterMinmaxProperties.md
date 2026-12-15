[**VkPhysicalDeviceSamplerFilterMinmaxProperties**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSamplerFilterMinmaxProperties.html) — Structure describing sampler filter minmax limits that can be supported by an implementation

The `VkPhysicalDeviceSamplerFilterMinmaxProperties` structure is defined as:

```c
// Provided by VK_VERSION_1_2
typedef struct VkPhysicalDeviceSamplerFilterMinmaxProperties {
    VkStructureType sType;
    void* pNext;
    VkBool32 filterMinmaxSingleComponentFormats;
    VkBool32 filterMinmaxImageComponentMapping;
} VkPhysicalDeviceSamplerFilterMinmaxProperties;
```

```c
// Provided by VK_EXT_sampler_filter_minmax
// Equivalent to VkPhysicalDeviceSamplerFilterMinmaxProperties
typedef VkPhysicalDeviceSamplerFilterMinmaxProperties VkPhysicalDeviceSamplerFilterMinmaxPropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## Description

- `filterMinmaxSingleComponentFormats` is a boolean value indicating whether a minimum set of required formats support min/max filtering.
- `filterMinmaxImageComponentMapping` is a boolean value indicating whether the implementation supports non-identity component mapping of the image when doing min/max filtering.

If the `VkPhysicalDeviceSamplerFilterMinmaxProperties` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

If `filterMinmaxSingleComponentFormats` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), the following formats **must** support the [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_FILTER\_MINMAX\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) feature with [VK\_IMAGE\_TILING\_OPTIMAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTiling.html), if they support [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html):

- [VK\_FORMAT\_R8\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- [VK\_FORMAT\_R8\_SNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- [VK\_FORMAT\_R16\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- [VK\_FORMAT\_R16\_SNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- [VK\_FORMAT\_R16\_SFLOAT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- [VK\_FORMAT\_R32\_SFLOAT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- [VK\_FORMAT\_D16\_UNORM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- [VK\_FORMAT\_X8\_D24\_UNORM\_PACK32](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- [VK\_FORMAT\_D32\_SFLOAT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- [VK\_FORMAT\_D16\_UNORM\_S8\_UINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- [VK\_FORMAT\_D24\_UNORM\_S8\_UINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- [VK\_FORMAT\_D32\_SFLOAT\_S8\_UINT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)

If the format is a depth/stencil format, this bit only specifies that the depth aspect (not the stencil aspect) of an image of this format supports min/max filtering, and that min/max filtering of the depth aspect is supported when depth compare is disabled in the sampler.

If `filterMinmaxImageComponentMapping` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) the component mapping of the image view used with min/max filtering **must** have been created with the `r` component set to the [identity swizzle](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-views-identity-mappings). Only the `r` component of the sampled image value is defined; reading other component values results in poison. If `filterMinmaxImageComponentMapping` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) this restriction does not apply and image component mapping works as normal.

## See Also

[VK\_EXT\_sampler\_filter\_minmax](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_sampler_filter_minmax.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
