[**VK_KHR_maintenance10**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance10.html) — device extension

## Description

[VK\_KHR\_maintenance10](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance10.html) adds a collection of minor features, none of which would warrant an entire extension of their own.

The new features are as follows:

- New image format feature bits that indicate support for copying depth or stencil aspects using non-graphics queue families
- If [vkCmdSetSampleMaskEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetSampleMaskEXT.html) is called with `pSampleMask` set to `NULL`, it is treated as if the mask has all bits set to `1`.
- Add vkCmdEndRendering2KHR as an extensible version of vkCmdEndRendering
- Add input attachment information to dynamic rendering
- Require that vertex inputs follow sRGB encoding when those formats are used, instead of being underspecified.
- Add a query to determine if sRGB images are resolved in nonlinear or linear space by default
- Add an optional feature to allow applications to override the default sRGB resolve behavior
- Add resolve mode and depth-stencil resolve support to `vkCmdResolveImage2` to bring it in-line with render pass attachment resolves

## New Commands

- [vkCmdEndRendering2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRendering2KHR.html)

## New Structures

- [VkRenderingEndInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingEndInfoKHR.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceMaintenance10FeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance10FeaturesKHR.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceMaintenance10PropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance10PropertiesKHR.html)
- Extending [VkRenderingAttachmentInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentInfo.html):

  - [VkRenderingAttachmentFlagsInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagsInfoKHR.html)
- Extending [VkResolveImageInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageInfo2.html):

  - [VkResolveImageModeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageModeInfoKHR.html)

## New Enums

- [VkRenderingAttachmentFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html)
- [VkResolveImageFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagBitsKHR.html)

## New Bitmasks

- [VkRenderingAttachmentFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagsKHR.html)
- [VkResolveImageFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagsKHR.html)

## New Enum Constants

- `VK_KHR_MAINTENANCE_10_EXTENSION_NAME`
- `VK_KHR_MAINTENANCE_10_SPEC_VERSION`
- Extending [VkAttachmentDescriptionFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescriptionFlagBits.html):

  - [VK\_ATTACHMENT\_DESCRIPTION\_RESOLVE\_ENABLE\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescriptionFlagBits.html)
  - [VK\_ATTACHMENT\_DESCRIPTION\_RESOLVE\_SKIP\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentDescriptionFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_10\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_10\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDERING\_ATTACHMENT\_FLAGS\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDERING\_END\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RESOLVE\_IMAGE\_MODE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4) or [VK\_KHR\_dynamic\_rendering\_local\_read](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering_local_read.html) and [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) or [VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html) is supported:

- Extending [VkRenderingAttachmentFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html):

  - [VK\_RENDERING\_ATTACHMENT\_INPUT\_ATTACHMENT\_FEEDBACK\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html)
- Extending [VkRenderingFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBits.html):

  - [VK\_RENDERING\_LOCAL\_READ\_CONCURRENT\_ACCESS\_CONTROL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html)

If [VK\_KHR\_format\_feature\_flags2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_format_feature_flags2.html) or [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) is supported:

- Extending [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html):

  - [VK\_FORMAT\_FEATURE\_2\_DEPTH\_COPY\_ON\_COMPUTE\_QUEUE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
  - [VK\_FORMAT\_FEATURE\_2\_DEPTH\_COPY\_ON\_TRANSFER\_QUEUE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
  - [VK\_FORMAT\_FEATURE\_2\_STENCIL\_COPY\_ON\_COMPUTE\_QUEUE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)
  - [VK\_FORMAT\_FEATURE\_2\_STENCIL\_COPY\_ON\_TRANSFER\_QUEUE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2KHR.html)

If [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) or [VK\_KHR\_copy\_commands2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_commands2.html) is supported:

- Extending [VkResolveImageFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagBitsKHR.html):

  - [VK\_RESOLVE\_IMAGE\_ENABLE\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagBitsKHR.html)
  - [VK\_RESOLVE\_IMAGE\_SKIP\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagBitsKHR.html)

If [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) or [VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html) is supported:

- Extending [VkRenderingAttachmentFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html):

  - [VK\_RENDERING\_ATTACHMENT\_RESOLVE\_ENABLE\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html)
  - [VK\_RENDERING\_ATTACHMENT\_RESOLVE\_SKIP\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html)
