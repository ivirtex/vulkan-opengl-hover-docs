[**VK_API_VERSION_VARIANT**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_API_VERSION_VARIANT.html) — Extract API variant number

`VK_API_VERSION_VARIANT` extracts the API variant number from a packed version number:

```c
// Provided by VK_VERSION_1_0
#define VK_API_VERSION_VARIANT(version) ((uint32_t)(version) >> 29U)
```

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html)
