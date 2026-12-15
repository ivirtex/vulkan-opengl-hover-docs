[**VkShaderInfoTypeAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInfoTypeAMD.html) — Enum specifying which type of shader information to query

Possible values of [vkGetShaderInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetShaderInfoAMD.html)::`infoType`, specifying the information being queried from a shader, are:

```c
// Provided by VK_AMD_shader_info
typedef enum VkShaderInfoTypeAMD {
    VK_SHADER_INFO_TYPE_STATISTICS_AMD = 0,
    VK_SHADER_INFO_TYPE_BINARY_AMD = 1,
    VK_SHADER_INFO_TYPE_DISASSEMBLY_AMD = 2,
} VkShaderInfoTypeAMD;
```

## Description

- [VK\_SHADER\_INFO\_TYPE\_STATISTICS\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInfoTypeAMD.html) specifies that device resources used by a shader will be queried.
- [VK\_SHADER\_INFO\_TYPE\_BINARY\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInfoTypeAMD.html) specifies that implementation-specific information will be queried.
- [VK\_SHADER\_INFO\_TYPE\_DISASSEMBLY\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInfoTypeAMD.html) specifies that human-readable disassembly of a shader will be queried.

## See Also

[VK\_AMD\_shader\_info](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_shader_info.html), [vkGetShaderInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetShaderInfoAMD.html)
