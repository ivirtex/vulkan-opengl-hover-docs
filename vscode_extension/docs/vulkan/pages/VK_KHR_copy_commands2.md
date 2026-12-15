[**VK_KHR_copy_commands2**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_commands2.html) — device extension

## Description

This extension provides extensible versions of the Vulkan buffer and image copy commands. The new commands are functionally identical to the core commands, except that their copy parameters are specified using extensible structures that can be used to pass extension-specific information.

The following extensible copy commands are introduced with this extension: [vkCmdCopyBuffer2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyBuffer2KHR.html), [vkCmdCopyImage2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImage2KHR.html), [vkCmdCopyBufferToImage2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyBufferToImage2KHR.html), [vkCmdCopyImageToBuffer2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImageToBuffer2KHR.html), [vkCmdBlitImage2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBlitImage2KHR.html), and [vkCmdResolveImage2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResolveImage2KHR.html). Each command contains an `*Info2KHR` structure parameter that includes `sType`/`pNext` members. Lower level structures describing each region to be copied are also extended with `sType`/`pNext` members.

## New Commands

- [vkCmdBlitImage2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBlitImage2KHR.html)
- [vkCmdCopyBuffer2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyBuffer2KHR.html)
- [vkCmdCopyBufferToImage2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyBufferToImage2KHR.html)
- [vkCmdCopyImage2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImage2KHR.html)
- [vkCmdCopyImageToBuffer2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImageToBuffer2KHR.html)
- [vkCmdResolveImage2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResolveImage2KHR.html)

## New Structures

- [VkBlitImageInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBlitImageInfo2KHR.html)
- [VkBufferCopy2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCopy2KHR.html)
- [VkBufferImageCopy2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferImageCopy2KHR.html)
- [VkCopyBufferInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyBufferInfo2KHR.html)
- [VkCopyBufferToImageInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyBufferToImageInfo2KHR.html)
- [VkCopyImageInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageInfo2KHR.html)
- [VkCopyImageToBufferInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyImageToBufferInfo2KHR.html)
- [VkImageBlit2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageBlit2KHR.html)
- [VkImageCopy2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCopy2KHR.html)
- [VkImageResolve2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageResolve2KHR.html)
- [VkResolveImageInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageInfo2KHR.html)

## New Enum Constants

- `VK_KHR_COPY_COMMANDS_2_EXTENSION_NAME`
- `VK_KHR_COPY_COMMANDS_2_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BLIT\_IMAGE\_INFO\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BUFFER\_COPY\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BUFFER\_IMAGE\_COPY\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_BUFFER\_INFO\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_BUFFER\_TO\_IMAGE\_INFO\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_IMAGE\_INFO\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_COPY\_IMAGE\_TO\_BUFFER\_INFO\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_BLIT\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_COPY\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_RESOLVE\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RESOLVE\_IMAGE\_INFO\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Promotion to Vulkan 1.3

Vulkan APIs in this extension are included in core Vulkan 1.3, with the KHR suffix omitted. External interactions defined by this extension, such as SPIR-V token names, retain their original names. The original Vulkan API names are still available as aliases of the core functionality.
