[**VkPipelineShaderStageModuleIdentifierCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageModuleIdentifierCreateInfoEXT.html) — Structure specifying an identifier for a shader module

An identifier **can** be provided instead of shader code in an attempt to compile pipelines without providing complete SPIR-V to the implementation.

The `VkPipelineShaderStageModuleIdentifierCreateInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_shader_module_identifier
typedef struct VkPipelineShaderStageModuleIdentifierCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    uint32_t identifierSize;
    const uint8_t* pIdentifier;
} VkPipelineShaderStageModuleIdentifierCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `identifierSize` is the size, in bytes, of the buffer pointed to by `pIdentifier`.
- `pIdentifier` is a pointer to a buffer of opaque data specifying an identifier.

## Description

Any identifier **can** be used. If the pipeline being created with identifier requires compilation to complete the pipeline creation call, pipeline compilation **must** fail as defined by [VK\_PIPELINE\_CREATE\_FAIL\_ON\_PIPELINE\_COMPILE\_REQUIRED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html).

`pIdentifier` and `identifierSize` **can** be obtained from an [VkShaderModuleIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleIdentifierEXT.html) queried earlier.

### Valid Usage

- If this structure is included in a `pNext` chain and `identifierSize` is not equal to 0, the [`shaderModuleIdentifier`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderModuleIdentifier) feature **must** be enabled
- If this structure is included in a `pNext` chain of [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html) and `identifierSize` is not equal to 0, the pipeline **must** be created with the [VK\_PIPELINE\_CREATE\_FAIL\_ON\_PIPELINE\_COMPILE\_REQUIRED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits.html) flag set
- `identifierSize` **must** be less-or-equal to [VK\_MAX\_SHADER\_MODULE\_IDENTIFIER\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_SHADER_MODULE_IDENTIFIER_SIZE_EXT.html)

## See Also

[VK\_EXT\_shader\_module\_identifier](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_module_identifier.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
