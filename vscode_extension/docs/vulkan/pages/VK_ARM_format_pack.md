[**VK_ARM_format_pack**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_format_pack.html) — device extension

## Description

This extension adds support for additional 1-, 2- and 4-component formats with 10, 12, or 14 bits of components in 16-bit containers.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceFormatPackFeaturesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFormatPackFeaturesARM.html)

## New Enum Constants

- `VK_ARM_FORMAT_PACK_EXTENSION_NAME`
- `VK_ARM_FORMAT_PACK_SPEC_VERSION`
- Extending [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html):

  - [VK\_FORMAT\_G14X2\_B14X2R14X2\_2PLANE\_420\_UNORM\_3PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_G14X2\_B14X2R14X2\_2PLANE\_422\_UNORM\_3PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R10X6G10X6B10X6A10X6\_UINT\_4PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R10X6G10X6\_UINT\_2PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R10X6\_UINT\_PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R12X4G12X4B12X4A12X4\_UINT\_4PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R12X4G12X4\_UINT\_2PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R12X4\_UINT\_PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R14X2G14X2B14X2A14X2\_UINT\_4PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R14X2G14X2B14X2A14X2\_UNORM\_4PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R14X2G14X2\_UINT\_2PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R14X2G14X2\_UNORM\_2PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R14X2\_UINT\_PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
  - [VK\_FORMAT\_R14X2\_UNORM\_PACK16\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_FORMAT\_PACK\_FEATURES\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
