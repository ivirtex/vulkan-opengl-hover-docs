[**VkPushConstantBankInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantBankInfoNV.html) — Structure specifying push constant bank information

The `VkPushConstantBankInfoNV` structure is defined as:

```c
// Provided by VK_NV_push_constant_bank
typedef struct VkPushConstantBankInfoNV {
    VkStructureType sType;
    const void* pNext;
    uint32_t bank;
} VkPushConstantBankInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `bank` is the index of the hardware bank into which the data is pushed.

## Description

This structure **can** be chained to [VkPushDataInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDataInfoEXT.html), [VkPushConstantsInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantsInfo.html), [VkDescriptorSetAndBindingMappingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAndBindingMappingEXT.html), and [VkIndirectCommandsLayoutTokenEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutTokenEXT.html) via the `pNext` chain to specify push constant bank placement:

- When chained to [VkPushDataInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDataInfoEXT.html), it specifies the hardware bank into which [vkCmdPushDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDataEXT.html) pushes the data.
- When chained to [VkPushConstantsInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantsInfo.html), it specifies the hardware bank into which [vkCmdPushConstants2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushConstants2.html) pushes the constants.
- When chained to [VkDescriptorSetAndBindingMappingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAndBindingMappingEXT.html), it specifies the hardware push data bank from which the push data is read.
- When chained to [VkIndirectCommandsLayoutTokenEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutTokenEXT.html) with [VK\_INDIRECT\_COMMANDS\_TOKEN\_TYPE\_PUSH\_DATA\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsTokenTypeEXT.html), it specifies the hardware bank into which indirect push data is placed.

This allows for more flexible push constant management in descriptor heap scenarios where shaders access different descriptors with specific bank requirements.

### Valid Usage

- When chained to [VkPushDataInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDataInfoEXT.html), if the command buffer is executing graphics operations, `bank` **must** be less than [VkPhysicalDevicePushConstantBankPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePushConstantBankPropertiesNV.html)::`maxGraphicsPushDataBanks`
- When chained to [VkPushDataInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushDataInfoEXT.html), if the command buffer is executing compute operations, `bank` **must** be less than [VkPhysicalDevicePushConstantBankPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePushConstantBankPropertiesNV.html)::`maxComputePushDataBanks`
- When chained to [VkPushConstantsInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantsInfo.html), if VkPushConstantsInfo::stageFlags includes a graphics stage then `bank` **must** be less than [VkPhysicalDevicePushConstantBankPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePushConstantBankPropertiesNV.html)::`maxGraphicsPushConstantBanks`
- When chained to [VkPushConstantsInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPushConstantsInfo.html), if VkPushConstantsInfo::stageFlags includes a compute stage then `bank` **must** be less than [VkPhysicalDevicePushConstantBankPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePushConstantBankPropertiesNV.html)::`maxComputePushConstantBanks`
- When chained to [VkDescriptorSetAndBindingMappingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAndBindingMappingEXT.html) for a graphics shader stage, `bank` **must** be less than [VkPhysicalDevicePushConstantBankPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePushConstantBankPropertiesNV.html)::`maxGraphicsPushDataBanks`
- When chained to [VkDescriptorSetAndBindingMappingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAndBindingMappingEXT.html) for a compute shader stage, `bank` **must** be less than [VkPhysicalDevicePushConstantBankPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePushConstantBankPropertiesNV.html)::`maxComputePushDataBanks`

## See Also

[VK\_NV\_push\_constant\_bank](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_push_constant_bank.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
