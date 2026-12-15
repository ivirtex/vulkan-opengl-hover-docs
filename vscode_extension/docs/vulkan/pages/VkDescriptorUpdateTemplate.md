[**VkDescriptorUpdateTemplate**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplate.html) — Opaque handle to a descriptor update template

A descriptor update template specifies a mapping from descriptor update information in host memory to descriptors in a descriptor set. It is designed to avoid passing redundant information to the driver when frequently updating the same set of descriptors in descriptor sets.

Descriptor update template objects are represented by `VkDescriptorUpdateTemplate` handles:

```c
// Provided by VK_VERSION_1_1
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkDescriptorUpdateTemplate)
```

```c
// Provided by VK_KHR_descriptor_update_template
// Equivalent to VkDescriptorUpdateTemplate
typedef VkDescriptorUpdateTemplate VkDescriptorUpdateTemplateKHR;
```
