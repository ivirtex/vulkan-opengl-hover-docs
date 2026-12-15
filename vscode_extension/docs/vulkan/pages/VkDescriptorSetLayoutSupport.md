[**VkDescriptorSetLayoutSupport**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutSupport.html) — Structure returning information about whether a descriptor set layout can be supported

Information about support for the descriptor set layout is returned in a `VkDescriptorSetLayoutSupport` structure:

```c
// Provided by VK_VERSION_1_1
typedef struct VkDescriptorSetLayoutSupport {
    VkStructureType sType;
    void* pNext;
    VkBool32 supported;
} VkDescriptorSetLayoutSupport;
```

```c
// Provided by VK_KHR_maintenance3
// Equivalent to VkDescriptorSetLayoutSupport
typedef VkDescriptorSetLayoutSupport VkDescriptorSetLayoutSupportKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `supported` specifies whether the descriptor set layout **can** be created.

## Description

`supported` will be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) if the descriptor set **can** be created, or else [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).

## See Also

[VK\_KHR\_maintenance3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance3.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetDescriptorSetLayoutSupport](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDescriptorSetLayoutSupport.html), [vkGetDescriptorSetLayoutSupport](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDescriptorSetLayoutSupport.html)
