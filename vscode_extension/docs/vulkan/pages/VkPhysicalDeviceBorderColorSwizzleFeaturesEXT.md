[**VkPhysicalDeviceBorderColorSwizzleFeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceBorderColorSwizzleFeaturesEXT.html) — Structure describing whether samplers with custom border colors require the component swizzle specified in order to have defined behavior

The `VkPhysicalDeviceBorderColorSwizzleFeaturesEXT` structure is defined as:

```c
// Provided by VK_EXT_border_color_swizzle
typedef struct VkPhysicalDeviceBorderColorSwizzleFeaturesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 borderColorSwizzle;
    VkBool32 borderColorSwizzleFromImage;
} VkPhysicalDeviceBorderColorSwizzleFeaturesEXT;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `borderColorSwizzle` indicates that defined values are returned by sampled image operations when used with a sampler that uses a [VK\_BORDER\_COLOR\_FLOAT\_OPAQUE\_BLACK](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html), [VK\_BORDER\_COLOR\_INT\_OPAQUE\_BLACK](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html), [VK\_BORDER\_COLOR\_FLOAT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html), or [VK\_BORDER\_COLOR\_INT\_CUSTOM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBorderColor.html) `borderColor` and an image view that uses a non-[identity component mapping](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-views-identity-mappings), when either `borderColorSwizzleFromImage` is enabled or the [VkSamplerBorderColorComponentMappingCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerBorderColorComponentMappingCreateInfoEXT.html) is specified.
- `borderColorSwizzleFromImage` indicates that the implementation will return the correct border color values from sampled image operations under the conditions expressed above, without the application having to specify the border color component mapping when creating the sampler object. If this feature bit is not set, applications **can** chain a [VkSamplerBorderColorComponentMappingCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerBorderColorComponentMappingCreateInfoEXT.html) structure when creating samplers for use with image views that do not have an [identity swizzle](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-image-views-identity-mappings) and, when those samplers are combined with image views using the same component mapping, sampled image operations that use opaque black or custom border colors will return the correct border color values.

## Description

If the `VkPhysicalDeviceBorderColorSwizzleFeaturesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceBorderColorSwizzleFeaturesEXT`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_border\_color\_swizzle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_border_color_swizzle.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
