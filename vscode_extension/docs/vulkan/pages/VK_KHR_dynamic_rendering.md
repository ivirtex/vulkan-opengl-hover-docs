[**VK_KHR_dynamic_rendering**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html) — device extension

## Description

This extension allows applications to create single-pass render pass instances without needing to create render pass objects or framebuffers. Dynamic render passes can also span across multiple primary command buffers, rather than relying on secondary command buffers.

This extension also incorporates [VK\_ATTACHMENT\_STORE\_OP\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) from `VK_QCOM_render_pass_store_ops`, enabling applications to avoid unnecessary synchronization when an attachment is not written during a render pass.

## New Commands

- [vkCmdBeginRenderingKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRenderingKHR.html)
- [vkCmdEndRenderingKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRenderingKHR.html)

## New Structures

- [VkRenderingAttachmentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentInfoKHR.html)
- [VkRenderingInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfoKHR.html)
- Extending [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html):

  - [VkCommandBufferInheritanceRenderingInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceRenderingInfoKHR.html)
- Extending [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html):

  - [VkPipelineRenderingCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRenderingCreateInfoKHR.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceDynamicRenderingFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDynamicRenderingFeaturesKHR.html)

## New Enums

- [VkRenderingFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html)

## New Bitmasks

- [VkRenderingFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagsKHR.html)

## New Enum Constants

- `VK_KHR_DYNAMIC_RENDERING_EXTENSION_NAME`
- `VK_KHR_DYNAMIC_RENDERING_SPEC_VERSION`
- Extending [VkAttachmentStoreOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html):

  - [VK\_ATTACHMENT\_STORE\_OP\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html)
- Extending [VkRenderingFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBits.html):

  - [VK\_RENDERING\_CONTENTS\_SECONDARY\_COMMAND\_BUFFERS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html)
  - [VK\_RENDERING\_RESUMING\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html)
  - [VK\_RENDERING\_SUSPENDING\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_COMMAND\_BUFFER\_INHERITANCE\_RENDERING\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DYNAMIC\_RENDERING\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_RENDERING\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDERING\_ATTACHMENT\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDERING\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Promotion to Vulkan 1.3

Vulkan APIs in this extension are included in core Vulkan 1.3, with the KHR suffix omitted. External interactions defined by this extension, such as SPIR-V token names, retain their original names. The original Vulkan API names are still available as aliases of the core functionality.
