[**VK_API_VERSION_MAJOR**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_API_VERSION_MAJOR.html) — Extract API major version number

`VK_API_VERSION_MAJOR` extracts the API major version number from a packed version number:

```c
// Provided by VK_VERSION_1_0
#define VK_API_VERSION_MAJOR(version) (((uint32_t)(version) >> 22U) & 0x7FU)
```

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html)
