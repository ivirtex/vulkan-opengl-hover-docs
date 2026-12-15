[**VK_EXT_image_tiling_control**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_tiling_control.html) — device extension

## Description

This extension provides per-image selection of optimal tiling arrangements by extending [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) with [VkImageTilingControlCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlCreateInfoEXT.html) when multiple arrangements are supported by the implementation.

[VK\_IMAGE\_TILING\_CONTROL\_DEFAULT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlEXT.html) **can** be set to use the tiling arrangement that is the same selection as with the [VkImageTilingControlCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlCreateInfoEXT.html) structure omitted.

[VK\_IMAGE\_TILING\_CONTROL\_MIN\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlEXT.html) **can** be set to minimize memory size requirements with reduced consideration for memory access performance.

[VK\_IMAGE\_TILING\_CONTROL\_MAX\_PERFORMANCE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlEXT.html) **can** be set to maximize memory access performance with reduced consideration for increases in memory size requirements.

## New Structures

- Extending [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html):

  - [VkImageTilingControlCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlCreateInfoEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceImageTilingControlFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageTilingControlFeaturesEXT.html)

## New Enums

- [VkImageTilingControlEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageTilingControlEXT.html)

## New Enum Constants

- `VK_EXT_IMAGE_TILING_CONTROL_EXTENSION_NAME`
- `VK_EXT_IMAGE_TILING_CONTROL_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_IMAGE\_TILING\_CONTROL\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_IMAGE\_TILING\_CONTROL\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
