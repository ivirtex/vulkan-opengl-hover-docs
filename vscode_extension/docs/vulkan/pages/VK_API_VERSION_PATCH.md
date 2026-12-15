[**VK_API_VERSION_PATCH**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_API_VERSION_PATCH.html) — Extract API patch version number

`VK_API_VERSION_PATCH` extracts the API patch version number from a packed version number:

```c
// Provided by VK_VERSION_1_0
#define VK_API_VERSION_PATCH(version) ((uint32_t)(version) & 0xFFFU)
```

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html)
