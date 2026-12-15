[**VK_KHR_imageless_framebuffer**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_imageless_framebuffer.html) — device extension

## Description

This extension allows framebuffers to be created without the need for creating images first, allowing more flexibility in how they are used, and avoiding the need for many of the confusing compatibility rules.

Framebuffers are now created with a small amount of additional metadata about the image views that will be used in [VkFramebufferAttachmentsCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferAttachmentsCreateInfoKHR.html), and the actual image views are provided at render pass begin time via [VkRenderPassAttachmentBeginInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassAttachmentBeginInfoKHR.html).

## Promotion to Vulkan 1.2

All functionality in this extension is included in core Vulkan 1.2, with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Structures

- [VkFramebufferAttachmentImageInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferAttachmentImageInfoKHR.html)
- Extending [VkFramebufferCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferCreateInfo.html):

  - [VkFramebufferAttachmentsCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferAttachmentsCreateInfoKHR.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceImagelessFramebufferFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceImagelessFramebufferFeaturesKHR.html)
- Extending [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html):

  - [VkRenderPassAttachmentBeginInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassAttachmentBeginInfoKHR.html)

## New Enum Constants

- `VK_KHR_IMAGELESS_FRAMEBUFFER_EXTENSION_NAME`
- `VK_KHR_IMAGELESS_FRAMEBUFFER_SPEC_VERSION`
- Extending [VkFramebufferCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferCreateFlagBits.html):

  - [VK\_FRAMEBUFFER\_CREATE\_IMAGELESS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebufferCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_FRAMEBUFFER\_ATTACHMENTS\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_FRAMEBUFFER\_ATTACHMENT\_IMAGE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_IMAGELESS\_FRAMEBUFFER\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDER\_PASS\_ATTACHMENT\_BEGIN\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
