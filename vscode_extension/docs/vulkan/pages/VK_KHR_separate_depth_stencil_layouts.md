[**VK_KHR_separate_depth_stencil_layouts**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_separate_depth_stencil_layouts.html) — device extension

## Description

This extension allows image memory barriers for depth/stencil images to have just one of the [VK\_IMAGE\_ASPECT\_DEPTH\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) or [VK\_IMAGE\_ASPECT\_STENCIL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) aspect bits set, rather than require both. This allows their layouts to be set independently. To support depth/stencil images with different layouts for the depth and stencil aspects, the depth/stencil attachment interface has been updated to support a separate layout for stencil.

## Promotion to Vulkan 1.2

All functionality in this extension is included in core Vulkan 1.2, with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Structures

- Extending [VkAttachmentDescription2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescription2.html):

  - [VkAttachmentDescriptionStencilLayoutKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescriptionStencilLayoutKHR.html)
- Extending [VkAttachmentReference2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReference2.html):

  - [VkAttachmentReferenceStencilLayoutKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReferenceStencilLayoutKHR.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceSeparateDepthStencilLayoutsFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSeparateDepthStencilLayoutsFeaturesKHR.html)

## New Enum Constants

- `VK_KHR_SEPARATE_DEPTH_STENCIL_LAYOUTS_EXTENSION_NAME`
- `VK_KHR_SEPARATE_DEPTH_STENCIL_LAYOUTS_SPEC_VERSION`
- Extending [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html):

  - [VK\_IMAGE\_LAYOUT\_DEPTH\_ATTACHMENT\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_DEPTH\_READ\_ONLY\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_STENCIL\_ATTACHMENT\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
  - [VK\_IMAGE\_LAYOUT\_STENCIL\_READ\_ONLY\_OPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ATTACHMENT\_DESCRIPTION\_STENCIL\_LAYOUT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_ATTACHMENT\_REFERENCE\_STENCIL\_LAYOUT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SEPARATE\_DEPTH\_STENCIL\_LAYOUTS\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
