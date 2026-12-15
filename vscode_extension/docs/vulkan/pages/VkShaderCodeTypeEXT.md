[**VkShaderCodeTypeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCodeTypeEXT.html) — Indicate a shader code type

Shader objects **can** be created using different types of shader code. Possible values of [VkShaderCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateInfoEXT.html)::`codeType`, are:

```c
// Provided by VK_EXT_shader_object
typedef enum VkShaderCodeTypeEXT {
    VK_SHADER_CODE_TYPE_BINARY_EXT = 0,
    VK_SHADER_CODE_TYPE_SPIRV_EXT = 1,
} VkShaderCodeTypeEXT;
```

## Description

- [VK\_SHADER\_CODE\_TYPE\_BINARY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCodeTypeEXT.html) specifies shader code in an opaque, implementation-defined binary format specific to the physical device.
- [VK\_SHADER\_CODE\_TYPE\_SPIRV\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCodeTypeEXT.html) specifies shader code in SPIR-V format.

## See Also

[VK\_EXT\_shader\_object](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_object.html), [VkShaderCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCreateInfoEXT.html)
