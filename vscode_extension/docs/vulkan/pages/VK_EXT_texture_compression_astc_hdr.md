[**VK_EXT_texture_compression_astc_hdr**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_texture_compression_astc_hdr.html) — device extension

## Description

This extension adds support for textures compressed using the Adaptive Scalable Texture Compression (ASTC) High Dynamic Range (HDR) profile.

When this extension is enabled, the HDR profile is supported for all ASTC formats listed in [ASTC Compressed Image Formats](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#appendix-compressedtex-astc).

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceTextureCompressionASTCHDRFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTextureCompressionASTCHDRFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_TEXTURE_COMPRESSION_ASTC_HDR_EXTENSION_NAME`
- `VK_EXT_TEXTURE_COMPRESSION_ASTC_HDR_SPEC_VERSION`
- Extending [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html):

  - [VK\_FORMAT\_ASTC\_10x10\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_10x5\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_10x6\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_10x8\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_12x10\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_12x12\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_4x4\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_5x4\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_5x5\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_6x5\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_6x6\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_8x5\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_8x6\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_ASTC\_8x8\_SFLOAT\_BLOCK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_TEXTURE\_COMPRESSION\_ASTC\_HDR\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Promotion to Vulkan 1.3

Vulkan APIs in this extension are included in core Vulkan 1.3, with the EXT suffix omitted. However, the feature is made optional in Vulkan 1.3. External interactions defined by this extension, such as SPIR-V token names, retain their original names. The original Vulkan API names are still available as aliases of the core functionality.
