[**VK_NV_push_constant_bank**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_push_constant_bank.html) — device extension

## Description

The [VK\_NV\_push\_constant\_bank](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_push_constant_bank.html) extension allows applications to specify a bank and offset for push constants, enabling more flexible push constant management in descriptor heap scenarios where shaders are able to access different descriptors.

Traditional push constants are placed in a default location, but this extension allows applications to specify which hardware constant bank to use and at what offset within that bank. This provides greater control over memory layout and enables more efficient use of hardware resources in advanced descriptor heap configurations.

The extension integrates with [VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html) by allowing `VkPushConstantBankInfoNV` structures to be chained to `VkDescriptorSetAndBindingMappingEXT`, `VkPushDataInfoEXT`, `VkPushConstantsInfo`, or `VkIndirectCommandsLayoutTokenEXT` structures, specifying the hardware bank where push constants should be placed as part of the descriptor heap mapping configuration or push data operations.

Key features include:

- Bank and offset specification for push constant placement
- Integration with descriptor heap mapping through structure chaining
- Support for GLSL shader qualifiers for bank and offset specification in SPIR-V
- Validation of bank bounds and alignment requirements
- Compatibility with existing push constant API

The number of available push constant banks is implementation-dependent and can be queried through separate limits in `VkPhysicalDevicePushConstantBankPropertiesNV`: `maxGraphicsPushConstantBanks` and `maxComputePushConstantBanks` for non-descriptor heap usage, and `maxGraphicsPushDataBanks` and `maxComputePushDataBanks` for descriptor heap scenarios. Applications must ensure bank indices remain within the appropriate implementation-defined range based on the shader type and usage context.

Shader support for banks and member offsets are defined by the [`SPV_NV_push_constant_bank`](https://github.khronos.org/SPIRV-Registry/extensions/NV/SPV_NV_push_constant_bank.html) SPIR-V extension, which can be used with the [`GLSL_NV_push_constant_bank`](https://github.com/KhronosGroup/GLSL/blob/main/extensions/nv/GLSL_NV_push_constant_bank.txt) GLSL extension.

## New SPIR-V Capabilities

- [`PushConstantBanksNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-PushConstantBanksNV)

## New SPIR-V Decorations

- [`BankNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-pushconstant-decorations-banknv)
- [`MemberOffsetNV`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-pushconstant-decorations-memberoffsetnv)

## New Structures

- Extending [VkDescriptorSetAndBindingMappingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAndBindingMappingEXT.html), [VkPushDataInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDataInfoEXT.html), [VkPushConstantsInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantsInfo.html), [VkIndirectCommandsLayoutTokenEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutTokenEXT.html):

  - [VkPushConstantBankInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantBankInfoNV.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevicePushConstantBankFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePushConstantBankFeaturesNV.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDevicePushConstantBankPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePushConstantBankPropertiesNV.html)

## New Enum Constants

- `VK_NV_PUSH_CONSTANT_BANK_EXTENSION_NAME`
- `VK_NV_PUSH_CONSTANT_BANK_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PUSH\_CONSTANT\_BANK\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PUSH\_CONSTANT\_BANK\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PUSH\_CONSTANT\_BANK\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
