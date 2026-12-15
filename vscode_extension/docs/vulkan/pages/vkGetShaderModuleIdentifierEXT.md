[**vkGetShaderModuleIdentifierEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetShaderModuleIdentifierEXT.html) — Query a unique identifier for a shader module

Shader modules have unique identifiers associated with them. To query an implementation provided identifier, call:

```c
// Provided by VK_EXT_shader_module_identifier
void vkGetShaderModuleIdentifierEXT(
    VkDevice device,
    VkShaderModule shaderModule,
    VkShaderModuleIdentifierEXT* pIdentifier);
```

## Parameters

- `device` is the logical device that created the shader module.
- `shaderModule` is the handle of the shader module.
- `pIdentifier` is a pointer to the returned [VkShaderModuleIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleIdentifierEXT.html).

## Description

The identifier returned by the implementation **must** only depend on `shaderModuleIdentifierAlgorithmUUID` and information provided in the [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html) which created `shaderModule`. The implementation **may** return equal identifiers for two different [VkShaderModuleCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleCreateInfo.html) structures if the difference does not affect pipeline compilation. Identifiers are only meaningful on different [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) objects if the device the identifier was queried from had the same [`shaderModuleIdentifierAlgorithmUUID`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-shaderModuleIdentifierAlgorithmUUID) as the device consuming the identifier.

### Valid Usage

- The [`shaderModuleIdentifier`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderModuleIdentifier) feature **must** be enabled

## See Also

[VK\_EXT\_shader\_module\_identifier](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_module_identifier.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkShaderModule](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModule.html), [VkShaderModuleIdentifierEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModuleIdentifierEXT.html)
