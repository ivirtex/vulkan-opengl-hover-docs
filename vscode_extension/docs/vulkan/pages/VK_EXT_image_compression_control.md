[**VK_EXT_image_compression_control**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_image_compression_control.html) — device extension

## Description

This extension enables fixed-rate image compression and adds the ability to control when this kind of compression can be applied. Many implementations support some form of framebuffer compression. This is typically transparent to applications as lossless compression schemes are used. With fixed-rate compression, the compression is done at a defined bitrate. Such compression algorithms generally produce results that are visually lossless, but the results are typically not bit-exact when compared to a non-compressed result. The implementation may not be able to use the requested compression rate in all cases. This extension adds a query that can be used to determine the compression scheme and rate that was applied to an image.

## New Commands

- [vkGetImageSubresourceLayout2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout2EXT.html)

## New Structures

- [VkImageSubresource2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresource2EXT.html)
- [VkSubresourceLayout2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout2EXT.html)
- Extending [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html), [VkPhysicalDeviceImageFormatInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageFormatInfo2.html):

  - [VkImageCompressionControlEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionControlEXT.html)
- Extending [VkImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties2.html), [VkSurfaceFormat2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceFormat2KHR.html), [VkSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout2.html):

  - [VkImageCompressionPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionPropertiesEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceImageCompressionControlFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImageCompressionControlFeaturesEXT.html)

## New Enums

- [VkImageCompressionFixedRateFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFixedRateFlagBitsEXT.html)
- [VkImageCompressionFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagBitsEXT.html)

## New Bitmasks

- [VkImageCompressionFixedRateFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFixedRateFlagsEXT.html)
- [VkImageCompressionFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCompressionFlagsEXT.html)

## New Enum Constants

- `VK_EXT_IMAGE_COMPRESSION_CONTROL_EXTENSION_NAME`
- `VK_EXT_IMAGE_COMPRESSION_CONTROL_SPEC_VERSION`
- Extending [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html):

  - [VK\_ERROR\_COMPRESSION\_EXHAUSTED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_IMAGE\_COMPRESSION\_CONTROL\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_COMPRESSION\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_SUBRESOURCE\_2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_IMAGE\_COMPRESSION\_CONTROL\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBRESOURCE\_LAYOUT\_2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
