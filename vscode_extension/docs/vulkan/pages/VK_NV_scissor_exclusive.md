[**VK_NV_scissor_exclusive**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_scissor_exclusive.html) — device extension

## Description

This extension adds support for an exclusive scissor test to Vulkan. The exclusive scissor test behaves like the scissor test, except that the exclusive scissor test fails for pixels inside the corresponding rectangle and passes for pixels outside the rectangle. If the same rectangle is used for both the scissor and exclusive scissor tests, the exclusive scissor test will pass if and only if the scissor test fails.

Version 2 of this extension introduces [VK\_DYNAMIC\_STATE\_EXCLUSIVE\_SCISSOR\_ENABLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html) and [vkCmdSetExclusiveScissorEnableNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetExclusiveScissorEnableNV.html). Applications that use this dynamic state must ensure the implementation advertises at least `specVersion` `2` of this extension.

## New Commands

- [vkCmdSetExclusiveScissorEnableNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetExclusiveScissorEnableNV.html)
- [vkCmdSetExclusiveScissorNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetExclusiveScissorNV.html)

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceExclusiveScissorFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExclusiveScissorFeaturesNV.html)
- Extending [VkPipelineViewportStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportStateCreateInfo.html):

  - [VkPipelineViewportExclusiveScissorStateCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineViewportExclusiveScissorStateCreateInfoNV.html)

## New Enum Constants

- `VK_NV_SCISSOR_EXCLUSIVE_EXTENSION_NAME`
- `VK_NV_SCISSOR_EXCLUSIVE_SPEC_VERSION`
- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_EXCLUSIVE\_SCISSOR\_ENABLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
  - [VK\_DYNAMIC\_STATE\_EXCLUSIVE\_SCISSOR\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_EXCLUSIVE\_SCISSOR\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_VIEWPORT\_EXCLUSIVE\_SCISSOR\_STATE\_CREATE\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
