[**VK_EXT_image_view_min_lod**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_view_min_lod.html) — device extension

## Description

This extension allows applications to clamp the minimum LOD value during [Image Level(s) Selection](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-image-level-selection), [Texel Gathering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-gather) and [Integer Texel Coordinate Operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-integer-coordinate-operations) with a given [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html) by [VkImageViewMinLodCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewMinLodCreateInfoEXT.html)::`minLod`.

This extension may be useful to restrict a [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html) to only mips which have been uploaded, and the use of fractional `minLod` can be useful for smoothly introducing new mip levels when using linear mipmap filtering.

## New Structures

- Extending [VkImageViewCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewCreateInfo.html):

  - [VkImageViewMinLodCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewMinLodCreateInfoEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceImageViewMinLodFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageViewMinLodFeaturesEXT.html)

## New Enum Constants

- `VK_EXT_IMAGE_VIEW_MIN_LOD_EXTENSION_NAME`
- `VK_EXT_IMAGE_VIEW_MIN_LOD_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_IMAGE\_VIEW\_MIN\_LOD\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_IMAGE\_VIEW\_MIN\_LOD\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
