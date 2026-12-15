[**VkShaderModuleIdentifierEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleIdentifierEXT.html) — A unique identifier for a shader module

[VkShaderModuleIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleIdentifierEXT.html) represents a shader module identifier returned by the implementation.

```c
// Provided by VK_EXT_shader_module_identifier
typedef struct VkShaderModuleIdentifierEXT {
    VkStructureType sType;
    void* pNext;
    uint32_t identifierSize;
    uint8_t identifier[VK_MAX_SHADER_MODULE_IDENTIFIER_SIZE_EXT];
} VkShaderModuleIdentifierEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `identifierSize` is the size, in bytes, of valid data returned in `identifier`.
- `identifier` is a buffer of opaque data specifying an identifier.

## Description

Any returned values beyond the first `identifierSize` bytes are [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison). Implementations **must** return an `identifierSize` greater than 0, and less-or-equal to [VK\_MAX\_SHADER\_MODULE\_IDENTIFIER\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_SHADER_MODULE_IDENTIFIER_SIZE_EXT.html).

Two identifiers are considered equal if `identifierSize` is equal and the first `identifierSize` bytes of `identifier` compare equal.

Implementations **may** return a different `identifierSize` for different modules. Implementations **should** ensure that `identifierSize` is large enough to uniquely define a shader module.

## See Also

[VK\_EXT\_shader\_module\_identifier](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_module_identifier.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetShaderModuleCreateInfoIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetShaderModuleCreateInfoIdentifierEXT.html), [vkGetShaderModuleIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetShaderModuleIdentifierEXT.html)
