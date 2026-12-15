[**VK_KHR_descriptor_update_template**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_descriptor_update_template.html) — device extension

## Description

Applications may wish to update a fixed set of descriptors in a large number of descriptor sets very frequently, i.e. during initialization phase or if it is required to rebuild descriptor sets for each frame. For those cases it is also not unlikely that all information required to update a single descriptor set is stored in a single struct. This extension provides a way to update a fixed set of descriptors in a single [VkDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSet.html) with a pointer to an application-defined data structure describing the new descriptors.

## Promotion to Vulkan 1.1

[vkCmdPushDescriptorSetWithTemplateKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDescriptorSetWithTemplateKHR.html) is included as an interaction with `VK_KHR_push_descriptor`. If Vulkan 1.1 and `VK_KHR_push_descriptor` are supported, this is included by `VK_KHR_push_descriptor`.

The base functionality in this extension is included in core Vulkan 1.1, with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Object Types

- [VkDescriptorUpdateTemplateKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateKHR.html)

## New Commands

- [vkCreateDescriptorUpdateTemplateKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDescriptorUpdateTemplateKHR.html)
- [vkDestroyDescriptorUpdateTemplateKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyDescriptorUpdateTemplateKHR.html)
- [vkUpdateDescriptorSetWithTemplateKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkUpdateDescriptorSetWithTemplateKHR.html)

If [VK\_KHR\_push\_descriptor](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_push_descriptor.html) is supported:

- [vkCmdPushDescriptorSetWithTemplateKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPushDescriptorSetWithTemplateKHR.html)

## New Structures

- [VkDescriptorUpdateTemplateCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateCreateInfoKHR.html)
- [VkDescriptorUpdateTemplateEntryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateEntryKHR.html)

## New Enums

- [VkDescriptorUpdateTemplateTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateTypeKHR.html)

## New Bitmasks

- [VkDescriptorUpdateTemplateCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateCreateFlagsKHR.html)

## New Enum Constants

- `VK_KHR_DESCRIPTOR_UPDATE_TEMPLATE_EXTENSION_NAME`
- `VK_KHR_DESCRIPTOR_UPDATE_TEMPLATE_SPEC_VERSION`
- Extending [VkDescriptorUpdateTemplateType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateType.html):

  - [VK\_DESCRIPTOR\_UPDATE\_TEMPLATE\_TYPE\_DESCRIPTOR\_SET\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateTypeKHR.html)
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_DESCRIPTOR\_UPDATE\_TEMPLATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DESCRIPTOR\_UPDATE\_TEMPLATE\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [VK\_EXT\_debug\_report](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_report.html) is supported:

- Extending [VkDebugReportObjectTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html):

  - [VK\_DEBUG\_REPORT\_OBJECT\_TYPE\_DESCRIPTOR\_UPDATE\_TEMPLATE\_KHR\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportObjectTypeEXT.html)

If [VK\_KHR\_push\_descriptor](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_push_descriptor.html) is supported:

- Extending [VkDescriptorUpdateTemplateType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateType.html):

  - [VK\_DESCRIPTOR\_UPDATE\_TEMPLATE\_TYPE\_PUSH\_DESCRIPTORS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateTypeKHR.html)
