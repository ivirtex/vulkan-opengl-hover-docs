[**VK_EXT_host_image_copy**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_host_image_copy.html) — device extension

## Description

This extension allows applications to copy data between host memory and images on the host processor, without staging the data through a GPU-accessible buffer. This removes the need to allocate and manage the buffer and its associated memory. On some architectures it may also eliminate an extra copy operation. This extension additionally allows applications to copy data between images on the host.

To support initializing a new image in preparation for a host copy, it is now possible to transition a new image to [VK\_IMAGE\_LAYOUT\_GENERAL](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) or other host-copyable layouts via [vkTransitionImageLayoutEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkTransitionImageLayoutEXT.html). Additionally, it is possible to perform copies that preserve the swizzling layout of the image by using the [VK\_HOST\_IMAGE\_COPY\_MEMCPY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlagBitsEXT.html) flag. In that case, the memory size needed for copies to or from a buffer can be retrieved by chaining [VkSubresourceHostMemcpySizeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceHostMemcpySizeEXT.html) to `pLayout` in [vkGetImageSubresourceLayout2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout2EXT.html).

## New Commands

- [vkCopyImageToImageEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyImageToImageEXT.html)
- [vkCopyImageToMemoryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyImageToMemoryEXT.html)
- [vkCopyMemoryToImageEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCopyMemoryToImageEXT.html)
- [vkGetImageSubresourceLayout2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSubresourceLayout2EXT.html)
- [vkTransitionImageLayoutEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkTransitionImageLayoutEXT.html)

## New Structures

- [VkCopyImageToImageInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToImageInfoEXT.html)
- [VkCopyImageToMemoryInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToMemoryInfoEXT.html)
- [VkCopyMemoryToImageInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageInfoEXT.html)
- [VkHostImageLayoutTransitionInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageLayoutTransitionInfoEXT.html)
- [VkImageSubresource2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresource2EXT.html)
- [VkImageToMemoryCopyEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageToMemoryCopyEXT.html)
- [VkMemoryToImageCopyEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryToImageCopyEXT.html)
- [VkSubresourceLayout2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout2EXT.html)
- Extending [VkImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties2.html):

  - [VkHostImageCopyDevicePerformanceQueryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyDevicePerformanceQueryEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceHostImageCopyFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceHostImageCopyFeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceHostImageCopyPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceHostImageCopyPropertiesEXT.html)
- Extending [VkSubresourceLayout2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceLayout2.html):

  - [VkSubresourceHostMemcpySizeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubresourceHostMemcpySizeEXT.html)

## New Enums

- [VkHostImageCopyFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlagBitsEXT.html)

## New Bitmasks

- [VkHostImageCopyFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlagsEXT.html)

## New Enum Constants

- `VK_EXT_HOST_IMAGE_COPY_EXTENSION_NAME`
- `VK_EXT_HOST_IMAGE_COPY_SPEC_VERSION`
- Extending [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html):

  - [VK\_FORMAT\_FEATURE\_2\_HOST\_IMAGE\_TRANSFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
- Extending [VkHostImageCopyFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlagBits.html):

  - [VK\_HOST\_IMAGE\_COPY\_MEMCPY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlagBitsEXT.html)
  - [VK\_HOST\_IMAGE\_COPY\_MEMCPY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHostImageCopyFlagBitsEXT.html)
- Extending [VkImageUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html):

  - [VK\_IMAGE\_USAGE\_HOST\_TRANSFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_COPY\_IMAGE\_TO\_IMAGE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_IMAGE\_TO\_MEMORY\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_MEMORY\_TO\_IMAGE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_HOST\_IMAGE\_COPY\_DEVICE\_PERFORMANCE\_QUERY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_HOST\_IMAGE\_LAYOUT\_TRANSITION\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_TO\_MEMORY\_COPY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_TO\_IMAGE\_COPY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_HOST\_IMAGE\_COPY\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_HOST\_IMAGE\_COPY\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SUBRESOURCE\_HOST\_MEMCPY\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Promotion to Vulkan 1.4

Functionality in this extension is included in core Vulkan 1.4, with the EXT suffix omitted. However, the feature is made optional in Vulkan 1.4. The original type, enum, and command names are still available as aliases of the core functionality.

A Vulkan 1.4 implementation that has a [VK\_QUEUE\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) queue must support either:

- the [`hostImageCopy`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-hostImageCopy) feature; or
- an additional queue that supports [VK\_QUEUE\_TRANSFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html).

Additionally, all queues supporting [VK\_QUEUE\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) or [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) must also advertise [VK\_QUEUE\_TRANSFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html).
