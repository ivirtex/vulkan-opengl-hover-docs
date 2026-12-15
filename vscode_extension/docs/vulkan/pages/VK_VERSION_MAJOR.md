[**VK_VERSION_MAJOR**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_MAJOR.html) — Extract API major version number

`VK_VERSION_MAJOR` extracts the API major version number from a packed version number:

> This functionality is superseded by [Vulkan Version 1.0](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.0). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-version-macros) for more information.

```c
// Provided by VK_VERSION_1_0
#define VK_VERSION_MAJOR(version) ((uint32_t)(version) >> 22U)
```

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html)
