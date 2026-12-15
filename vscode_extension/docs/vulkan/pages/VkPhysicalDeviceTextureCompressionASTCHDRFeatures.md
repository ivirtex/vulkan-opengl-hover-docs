[**VkPhysicalDeviceTextureCompressionASTCHDRFeatures**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTextureCompressionASTCHDRFeatures.html) — Structure describing ASTC HDR features that can be supported by an implementation

The `VkPhysicalDeviceTextureCompressionASTCHDRFeatures` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkPhysicalDeviceTextureCompressionASTCHDRFeatures {
    VkStructureType sType;
    void* pNext;
    VkBool32 textureCompressionASTC_HDR;
} VkPhysicalDeviceTextureCompressionASTCHDRFeatures;
```

```c
// Provided by VK_EXT_texture_compression_astc_hdr
// Equivalent to VkPhysicalDeviceTextureCompressionASTCHDRFeatures
typedef VkPhysicalDeviceTextureCompressionASTCHDRFeatures VkPhysicalDeviceTextureCompressionASTCHDRFeaturesEXT;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## Description

- `textureCompressionASTC_HDR` indicates whether all of the ASTC HDR compressed texture formats are supported. If this feature is enabled, then the [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html), [VK\_FORMAT\_FEATURE\_BLIT\_SRC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) and [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_FILTER\_LINEAR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) features **must** be supported in `optimalTilingFeatures` for the following formats:

  - [VK\_FORMAT\_ASTC\_4x4\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_5x4\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_5x5\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_6x5\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_6x6\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_8x5\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_8x6\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_8x8\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_10x5\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_10x6\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_10x8\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_10x10\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_12x10\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_12x12\_SFLOAT\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)

    To query for additional properties, or if the feature is not enabled, [vkGetPhysicalDeviceFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFormatProperties.html) and [vkGetPhysicalDeviceImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceImageFormatProperties.html) **can** be used to check for supported properties of individual formats as normal.

If the `VkPhysicalDeviceTextureCompressionASTCHDRFeatures` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceTextureCompressionASTCHDRFeatures`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_texture\_compression\_astc\_hdr](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_texture_compression_astc_hdr.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
