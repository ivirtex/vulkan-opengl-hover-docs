[**VK_MAKE_VERSION**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAKE_VERSION.html) — Construct an API version number

`VK_MAKE_VERSION` constructs an API version number.

> This functionality is superseded by [Vulkan Version 1.0](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.0). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-version-macros) for more information.

```c
// Provided by VK_VERSION_1_0
#define VK_MAKE_VERSION(major, minor, patch) \
    ((((uint32_t)(major)) << 22U) | (((uint32_t)(minor)) << 12U) | ((uint32_t)(patch)))
```

## Description

- `major` is the major version number.
- `minor` is the minor version number.
- `patch` is the patch version number.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkApplicationInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkApplicationInfo.html), [vkCreateInstance](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateInstance.html)
