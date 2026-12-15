[**VK_VALVE_descriptor_set_host_mapping**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VALVE_descriptor_set_host_mapping.html) — device extension

## Description

This extension allows applications to directly query a host pointer for a [VkDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSet.html) which **can** be used to copy descriptors between descriptor sets without the use of an API command. Memory offsets and sizes for descriptors **can** be queried from a [VkDescriptorSetLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayout.html) as well.

> There is currently no specification language written for this extension. The links to APIs defined by the extension are to stubs that only include generated content such as API declarations and implicit valid usage statements.

> This extension is only intended for use in specific embedded environments with known implementation details, and is therefore undocumented.

## New Commands

- [vkGetDescriptorSetHostMappingVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDescriptorSetHostMappingVALVE.html)
- [vkGetDescriptorSetLayoutHostMappingInfoVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDescriptorSetLayoutHostMappingInfoVALVE.html)

## New Structures

- [VkDescriptorSetBindingReferenceVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetBindingReferenceVALVE.html)
- [VkDescriptorSetLayoutHostMappingInfoVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutHostMappingInfoVALVE.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceDescriptorSetHostMappingFeaturesVALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorSetHostMappingFeaturesVALVE.html)

## New Enum Constants

- `VK_VALVE_DESCRIPTOR_SET_HOST_MAPPING_EXTENSION_NAME`
- `VK_VALVE_DESCRIPTOR_SET_HOST_MAPPING_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DESCRIPTOR\_SET\_BINDING\_REFERENCE\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DESCRIPTOR\_SET\_LAYOUT\_HOST\_MAPPING\_INFO\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_DESCRIPTOR\_SET\_HOST\_MAPPING\_FEATURES\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
