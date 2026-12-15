[**VkDescriptorUpdateTemplateType**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateType.html) — Indicates the valid usage of the descriptor update template

The descriptor update template type is determined by the [VkDescriptorUpdateTemplateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateCreateInfo.html)::`templateType` property, which takes the following values:

```c
// Provided by VK_VERSION_1_1
typedef enum VkDescriptorUpdateTemplateType {
    VK_DESCRIPTOR_UPDATE_TEMPLATE_TYPE_DESCRIPTOR_SET = 0,
  // Provided by VK_VERSION_1_4
    VK_DESCRIPTOR_UPDATE_TEMPLATE_TYPE_PUSH_DESCRIPTORS = 1,
  // Provided by VK_KHR_descriptor_update_template with VK_KHR_push_descriptor, VK_KHR_push_descriptor with VK_VERSION_1_1 or VK_KHR_descriptor_update_template
    VK_DESCRIPTOR_UPDATE_TEMPLATE_TYPE_PUSH_DESCRIPTORS_KHR = VK_DESCRIPTOR_UPDATE_TEMPLATE_TYPE_PUSH_DESCRIPTORS,
  // Provided by VK_KHR_descriptor_update_template
    VK_DESCRIPTOR_UPDATE_TEMPLATE_TYPE_DESCRIPTOR_SET_KHR = VK_DESCRIPTOR_UPDATE_TEMPLATE_TYPE_DESCRIPTOR_SET,
} VkDescriptorUpdateTemplateType;
```

```c
// Provided by VK_KHR_descriptor_update_template
// Equivalent to VkDescriptorUpdateTemplateType
typedef VkDescriptorUpdateTemplateType VkDescriptorUpdateTemplateTypeKHR;
```

## Description

- [VK\_DESCRIPTOR\_UPDATE\_TEMPLATE\_TYPE\_DESCRIPTOR\_SET](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateTypeKHR.html) specifies that the descriptor update template will be used for descriptor set updates only.
- [VK\_DESCRIPTOR\_UPDATE\_TEMPLATE\_TYPE\_PUSH\_DESCRIPTORS](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateTypeKHR.html) specifies that the descriptor update template will be used for push descriptor updates only.

## See Also

[VK\_KHR\_descriptor\_update\_template](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_descriptor_update_template.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkDescriptorUpdateTemplateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplateCreateInfo.html)
