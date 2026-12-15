[**VK_API_VERSION_MINOR**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_API_VERSION_MINOR.html) — Extract API minor version number

`VK_API_VERSION_MINOR` extracts the API minor version number from a packed version number:

```c
// Provided by VK_VERSION_1_0
#define VK_API_VERSION_MINOR(version) (((uint32_t)(version) >> 12U) & 0x3FFU)
```

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html)
