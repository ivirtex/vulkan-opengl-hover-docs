[**VK_OHOS_external_memory**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_OHOS_external_memory.html) — device extension

## Description

This extension enables an application to: import Open Harmony OS [OH\_NativeBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/OH_NativeBuffer.html) objects created outside of Vulkan device into Vulkan memory objects, where they can be bound to images and buffers. It also allows an application to obtain the properties of [OH\_NativeBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/OH_NativeBuffer.html) object.

## New Base Types

- [OH\_NativeBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/OH_NativeBuffer.html)

## New Commands

- [vkGetMemoryNativeBufferOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetMemoryNativeBufferOHOS.html)
- [vkGetNativeBufferPropertiesOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetNativeBufferPropertiesOHOS.html)

## New Structures

- [VkMemoryGetNativeBufferInfoOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryGetNativeBufferInfoOHOS.html)
- [VkNativeBufferPropertiesOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkNativeBufferPropertiesOHOS.html)
- Extending [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), [VkSamplerYcbcrConversionCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html), [VkAttachmentDescription2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription2.html), [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html):

  - [VkExternalFormatOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFormatOHOS.html)
- Extending [VkImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties2.html):

  - [VkNativeBufferUsageOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkNativeBufferUsageOHOS.html)
- Extending [VkMemoryAllocateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryAllocateInfo.html):

  - [VkImportNativeBufferInfoOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportNativeBufferInfoOHOS.html)
- Extending [VkNativeBufferPropertiesOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkNativeBufferPropertiesOHOS.html):

  - [VkNativeBufferFormatPropertiesOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkNativeBufferFormatPropertiesOHOS.html)

## New Enum Constants

- `VK_OHOS_EXTERNAL_MEMORY_EXTENSION_NAME`
- `VK_OHOS_EXTERNAL_MEMORY_SPEC_VERSION`
- Extending [VkExternalMemoryHandleTypeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBits.html):

  - [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_OH\_NATIVE\_BUFFER\_BIT\_OHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_EXTERNAL\_FORMAT\_OHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMPORT\_NATIVE\_BUFFER\_INFO\_OHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_MEMORY\_GET\_NATIVE\_BUFFER\_INFO\_OHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_NATIVE\_BUFFER\_FORMAT\_PROPERTIES\_OHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_NATIVE\_BUFFER\_PROPERTIES\_OHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_NATIVE\_BUFFER\_USAGE\_OHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
