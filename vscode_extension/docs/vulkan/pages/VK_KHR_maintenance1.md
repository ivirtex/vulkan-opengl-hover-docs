[**VK_KHR_maintenance1**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance1.html) — device extension

## Description

`VK_KHR_maintenance1` adds a collection of minor features that were intentionally left out or overlooked from the original Vulkan 1.0 release.

The new features are as follows:

- Allow 2D and 2D array image views to be created from 3D images, which can then be used as color framebuffer attachments. This allows applications to render to slices of a 3D image.
- Support [vkCmdCopyImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyImage.html) between 2D array layers and 3D slices. This extension allows copying from layers of a 2D array image to slices of a 3D image and vice versa.
- Allow negative height to be specified in the [VkViewport](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewport.html)::`height` field to perform y-inversion of the clip-space to framebuffer-space transform. This allows apps to avoid having to use `gl_Position.y = -gl_Position.y` in shaders also targeting other APIs.
- Allow implementations to express support for doing just transfers and clears of image formats that they otherwise support no other format features for. This is done by adding new format feature flags [VK\_FORMAT\_FEATURE\_TRANSFER\_SRC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) and [VK\_FORMAT\_FEATURE\_TRANSFER\_DST\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html).
- Support [vkCmdFillBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdFillBuffer.html) on transfer-only queues. Previously [vkCmdFillBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdFillBuffer.html) was defined to only work on command buffers allocated from command pools which support graphics or compute queues. It is now allowed on queues that just support transfer operations.
- Fix the inconsistency of how error conditions are returned between the [vkCreateGraphicsPipelines](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateGraphicsPipelines.html) and [vkCreateComputePipelines](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateComputePipelines.html) functions and the [vkAllocateDescriptorSets](https://docs.vulkan.org/refpages/latest/refpages/source/vkAllocateDescriptorSets.html) and [vkAllocateCommandBuffers](https://docs.vulkan.org/refpages/latest/refpages/source/vkAllocateCommandBuffers.html) functions.
- Add new [VK\_ERROR\_OUT\_OF\_POOL\_MEMORY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) error so implementations can give a more precise reason for [vkAllocateDescriptorSets](https://docs.vulkan.org/refpages/latest/refpages/source/vkAllocateDescriptorSets.html) failures.
- Add a new command [vkTrimCommandPoolKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkTrimCommandPoolKHR.html) which gives the implementation an opportunity to release any unused command pool memory back to the system.

## Promotion to Vulkan 1.1

All functionality in this extension is included in core Vulkan 1.1, with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Commands

- [vkTrimCommandPoolKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkTrimCommandPoolKHR.html)

## New Bitmasks

- [VkCommandPoolTrimFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolTrimFlagsKHR.html)

## New Enum Constants

- `VK_KHR_MAINTENANCE1_EXTENSION_NAME`
- `VK_KHR_MAINTENANCE1_SPEC_VERSION`
- `VK_KHR_MAINTENANCE_1_EXTENSION_NAME`
- `VK_KHR_MAINTENANCE_1_SPEC_VERSION`
- Extending [VkFormatFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html):

  - [VK\_FORMAT\_FEATURE\_TRANSFER\_DST\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
  - [VK\_FORMAT\_FEATURE\_TRANSFER\_SRC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- Extending [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html):

  - [VK\_IMAGE\_CREATE\_2D\_ARRAY\_COMPATIBLE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
- Extending [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html):

  - [VK\_ERROR\_OUT\_OF\_POOL\_MEMORY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
