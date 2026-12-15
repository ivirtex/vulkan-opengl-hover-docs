[**VkDescriptorGetInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorGetInfoEXT.html) — Structure specifying parameters of descriptor to get

Information about the descriptor to get is passed in a `VkDescriptorGetInfoEXT` structure:

> This functionality is superseded by [VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-descriptor-sets) for more information.

```c
// Provided by VK_EXT_descriptor_buffer
typedef struct VkDescriptorGetInfoEXT {
    VkStructureType        sType;
    const void*            pNext;
    VkDescriptorType       type;
    VkDescriptorDataEXT    data;
} VkDescriptorGetInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `type` is the type of descriptor to get.
- `data` is a [VkDescriptorDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorDataEXT.html) union containing the information needed to get the descriptor.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorGetInfoEXT.html#_description)

## See Also

[VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html), [VkDescriptorDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorDataEXT.html), [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetDescriptorEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDescriptorEXT.html)
