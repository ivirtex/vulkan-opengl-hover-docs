[**VK_NV_device_generated_commands_compute**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_generated_commands_compute.html) — device extension

## Description

This extension allows the device to generate commands for binding compute pipelines, setting push constants and launching compute dispatches.

## New Commands

- [vkCmdUpdatePipelineIndirectBufferNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdUpdatePipelineIndirectBufferNV.html)
- [vkGetPipelineIndirectDeviceAddressNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelineIndirectDeviceAddressNV.html)
- [vkGetPipelineIndirectMemoryRequirementsNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelineIndirectMemoryRequirementsNV.html)

## New Structures

- [VkBindPipelineIndirectCommandNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindPipelineIndirectCommandNV.html)
- [VkPipelineIndirectDeviceAddressInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineIndirectDeviceAddressInfoNV.html)
- Extending [VkComputePipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputePipelineCreateInfo.html):

  - [VkComputePipelineIndirectBufferInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputePipelineIndirectBufferInfoNV.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceDeviceGeneratedCommandsComputeFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDeviceGeneratedCommandsComputeFeaturesNV.html)

## New Enum Constants

- `VK_NV_DEVICE_GENERATED_COMMANDS_COMPUTE_EXTENSION_NAME`
- `VK_NV_DEVICE_GENERATED_COMMANDS_COMPUTE_SPEC_VERSION`
- Extending [VkDescriptorSetLayoutCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html):

  - [VK\_DESCRIPTOR\_SET\_LAYOUT\_CREATE\_INDIRECT\_BINDABLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutCreateFlagBits.html)
- Extending [VkIndirectCommandsTokenTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html):

  - [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_DISPATCH\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html)
  - [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PIPELINE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeNV.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_COMPUTE\_PIPELINE\_INDIRECT\_BUFFER\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DEVICE\_GENERATED\_COMMANDS\_COMPUTE\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_INDIRECT\_DEVICE\_ADDRESS\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
