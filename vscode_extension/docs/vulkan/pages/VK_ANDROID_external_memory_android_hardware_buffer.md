[**VK_ANDROID_external_memory_android_hardware_buffer**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ANDROID_external_memory_android_hardware_buffer.html) — device extension

## Description

This extension enables an application to import Android [AHardwareBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/AHardwareBuffer.html) objects created outside of the Vulkan device into Vulkan memory objects, where they **can** be bound to images and buffers. It also allows exporting an [AHardwareBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/AHardwareBuffer.html) from a Vulkan memory object for symmetry with other operating systems. But since not all [AHardwareBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/AHardwareBuffer.html) usages and formats have Vulkan equivalents, exporting from Vulkan provides strictly less functionality than creating the [AHardwareBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/AHardwareBuffer.html) externally and importing it.

Some [AHardwareBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/AHardwareBuffer.html) images have implementation-defined *external formats* that **may** not correspond to Vulkan formats. Sampler Y′CBCR conversion **can** be used to sample from these images and convert them to a known color space.

## New Base Types

- [AHardwareBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/AHardwareBuffer.html)

## New Commands

- [vkGetAndroidHardwareBufferPropertiesANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetAndroidHardwareBufferPropertiesANDROID.html)
- [vkGetMemoryAndroidHardwareBufferANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryAndroidHardwareBufferANDROID.html)

## New Structures

- [VkAndroidHardwareBufferPropertiesANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidHardwareBufferPropertiesANDROID.html)
- [VkMemoryGetAndroidHardwareBufferInfoANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetAndroidHardwareBufferInfoANDROID.html)
- Extending [VkAndroidHardwareBufferPropertiesANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidHardwareBufferPropertiesANDROID.html):

  - [VkAndroidHardwareBufferFormatPropertiesANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidHardwareBufferFormatPropertiesANDROID.html)
- Extending [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), [VkSamplerYcbcrConversionCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html), [VkAttachmentDescription2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription2.html), [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html):

  - [VkExternalFormatANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFormatANDROID.html)
- Extending [VkImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties2.html):

  - [VkAndroidHardwareBufferUsageANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidHardwareBufferUsageANDROID.html)
- Extending [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html):

  - [VkImportAndroidHardwareBufferInfoANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportAndroidHardwareBufferInfoANDROID.html)

If [VK\_KHR\_format\_feature\_flags2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_format_feature_flags2.html) or [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) is supported:

- Extending [VkAndroidHardwareBufferPropertiesANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidHardwareBufferPropertiesANDROID.html):

  - [VkAndroidHardwareBufferFormatProperties2ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidHardwareBufferFormatProperties2ANDROID.html)

## New Enum Constants

- `VK_ANDROID_EXTERNAL_MEMORY_ANDROID_HARDWARE_BUFFER_EXTENSION_NAME`
- `VK_ANDROID_EXTERNAL_MEMORY_ANDROID_HARDWARE_BUFFER_SPEC_VERSION`
- Extending [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html):

  - [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_ANDROID\_HARDWARE\_BUFFER\_BIT\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ANDROID\_HARDWARE\_BUFFER\_FORMAT\_PROPERTIES\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_ANDROID\_HARDWARE\_BUFFER\_PROPERTIES\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_ANDROID\_HARDWARE\_BUFFER\_USAGE\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXTERNAL\_FORMAT\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMPORT\_ANDROID\_HARDWARE\_BUFFER\_INFO\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_GET\_ANDROID\_HARDWARE\_BUFFER\_INFO\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_KHR\_format\_feature\_flags2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_format_feature_flags2.html) or [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) is supported:

- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ANDROID\_HARDWARE\_BUFFER\_FORMAT\_PROPERTIES\_2\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
