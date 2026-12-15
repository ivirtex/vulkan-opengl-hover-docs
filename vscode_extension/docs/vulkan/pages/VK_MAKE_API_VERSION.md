[**VK_MAKE_API_VERSION**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAKE_API_VERSION.html) — Construct an API version number

`VK_MAKE_API_VERSION` constructs an API version number.

```c
// Provided by VK_VERSION_1_0
#define VK_MAKE_API_VERSION(variant, major, minor, patch) \
    ((((uint32_t)(variant)) << 29U) | (((uint32_t)(major)) << 22U) | (((uint32_t)(minor)) << 12U) | ((uint32_t)(patch)))
```

## Description

- `variant` is the variant number.
- `major` is the major version number.
- `minor` is the minor version number.
- `patch` is the patch version number.

## See Also

[VK\_API\_VERSION](https://docs.vulkan.org/refpages/latest/refpages/source/VK_API_VERSION.html), [VK\_API\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_API_VERSION_1_0.html), [VK\_API\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_API_VERSION_1_1.html), [VK\_API\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_API_VERSION_1_2.html), [VK\_API\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_API_VERSION_1_3.html), [VK\_API\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_API_VERSION_1_4.html), [VK\_HEADER\_VERSION\_COMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_HEADER_VERSION_COMPLETE.html), [VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkApplicationInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkApplicationInfo.html), [vkCreateInstance](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateInstance.html)
