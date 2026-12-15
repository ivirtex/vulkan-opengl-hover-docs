[**VK_EXT_rgba10x6_formats**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_rgba10x6_formats.html) — device extension

## Description

This extension enables the [VK\_FORMAT\_R10X6G10X6B10X6A10X6\_UNORM\_4PACK16](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) format to be used without a [sampler Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#samplers-YCbCr-conversion) enabled.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceRGBA10X6FormatsFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceRGBA10X6FormatsFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_RGBA10X6_FORMATS_EXTENSION_NAME`
- `VK_EXT_RGBA10X6_FORMATS_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_RGBA10X6\_FORMATS\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
