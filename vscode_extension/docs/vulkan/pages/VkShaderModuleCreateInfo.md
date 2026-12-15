[**VkShaderModuleCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html) — Structure specifying parameters of a newly created shader module

The `VkShaderModuleCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkShaderModuleCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkShaderModuleCreateFlags flags;
    size_t codeSize;
    const uint32_t* pCode;
} VkShaderModuleCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `codeSize` is the size, in bytes, of the code pointed to by `pCode`.
- `pCode` is a pointer to code that is used to create the shader module. The type and format of the code is determined from the content of the memory addressed by `pCode`.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkShaderModuleCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateShaderModule](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateShaderModule.html), [vkGetShaderModuleCreateInfoIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetShaderModuleCreateInfoIdentifierEXT.html)
