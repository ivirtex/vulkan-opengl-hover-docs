[**VK_API_VERSION**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_API_VERSION.html) — Deprecated version number macro

`VK_API_VERSION` is now commented out of `vulkan_core.h` and **cannot** be used.

> This functionality is superseded by [Vulkan Version 1.0](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.0). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-version-macros) for more information.

```c
// Provided by VK_VERSION_1_0
//#define VK_API_VERSION VK_MAKE_API_VERSION(0, 1, 0, 0) // Patch version should always be set to 0
```

## See Also

[VK\_MAKE\_API\_VERSION](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAKE_API_VERSION.html), [VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html)
