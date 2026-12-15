[**VkPhysicalDeviceTextureCompressionASTC3DFeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTextureCompressionASTC3DFeaturesEXT.html) — Structure describing ASTC 3D features that can be supported by an implementation

The `VkPhysicalDeviceTextureCompressionASTC3DFeaturesEXT` structure is defined as:

```c
// Provided by VK_EXT_texture_compression_astc_3d
typedef struct VkPhysicalDeviceTextureCompressionASTC3DFeaturesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 textureCompressionASTC_3D;
} VkPhysicalDeviceTextureCompressionASTC3DFeaturesEXT;
```

## Members

This structure describes the following feature:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `textureCompressionASTC_3D` indicates whether all of the ASTC 3D compressed texture formats are supported. If this feature is enabled, then the [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html), [VK\_FORMAT\_FEATURE\_BLIT\_SRC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) and [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_FILTER\_LINEAR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) features **must** be supported in `optimalTilingFeatures` for the following formats:

  - [VK\_FORMAT\_ASTC\_3x3x3\_UNORM\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_3x3x3\_SRGB\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_3x3x3\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_4x3x3\_UNORM\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_4x3x3\_SRGB\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_4x3x3\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_4x4x3\_UNORM\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_4x4x3\_SRGB\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_4x4x3\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_4x4x4\_UNORM\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_4x4x4\_SRGB\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_4x4x4\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_5x4x4\_UNORM\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_5x4x4\_SRGB\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_5x4x4\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_5x5x4\_UNORM\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_5x5x4\_SRGB\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_5x5x4\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_5x5x5\_UNORM\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_5x5x5\_SRGB\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_5x5x5\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_6x5x5\_UNORM\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_6x5x5\_SRGB\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_6x5x5\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_6x6x5\_UNORM\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_6x6x5\_SRGB\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_6x6x5\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_6x6x6\_UNORM\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_6x6x6\_SRGB\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_6x6x6\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)

## Description

If the `VkPhysicalDeviceTextureCompressionASTC3DFeaturesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceTextureCompressionASTC3DFeaturesEXT`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_texture\_compression\_astc\_3d](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_texture_compression_astc_3d.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
