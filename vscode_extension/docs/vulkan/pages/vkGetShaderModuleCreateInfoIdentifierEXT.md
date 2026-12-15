[**vkGetShaderModuleCreateInfoIdentifierEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetShaderModuleCreateInfoIdentifierEXT.html) — Query a unique identifier for a shader module create info

[VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html) structures have unique identifiers associated with them. To query an implementation provided identifier, call:

```c
// Provided by VK_EXT_shader_module_identifier
void vkGetShaderModuleCreateInfoIdentifierEXT(
    VkDevice device,
    const VkShaderModuleCreateInfo* pCreateInfo,
    VkShaderModuleIdentifierEXT* pIdentifier);
```

## Parameters

- `device` is the logical device that **can** create a [VkShaderModule](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModule.html) from `pCreateInfo`.
- `pCreateInfo` is a pointer to a [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html) structure.
- `pIdentifier` is a pointer to the returned [VkShaderModuleIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleIdentifierEXT.html).

## Description

The identifier returned by the implementation **must** only depend on `shaderModuleIdentifierAlgorithmUUID` and information provided in the [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html). The implementation **may** return equal identifiers for two different [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html) structures if the difference does not affect pipeline compilation. Identifiers are only meaningful on different [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) objects if the device the identifier was queried from had the same [`shaderModuleIdentifierAlgorithmUUID`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-shaderModuleIdentifierAlgorithmUUID) as the device consuming the identifier.

The identifier returned by the implementation in [vkGetShaderModuleCreateInfoIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetShaderModuleCreateInfoIdentifierEXT.html) **must** be equal to the identifier returned by [vkGetShaderModuleIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetShaderModuleIdentifierEXT.html) given equivalent definitions of [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html) and any chained `pNext` structures.

### Valid Usage

- The [`shaderModuleIdentifier`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderModuleIdentifier) feature **must** be enabled

## See Also

[VK\_EXT\_shader\_module\_identifier](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_module_identifier.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html), [VkShaderModuleIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleIdentifierEXT.html)
