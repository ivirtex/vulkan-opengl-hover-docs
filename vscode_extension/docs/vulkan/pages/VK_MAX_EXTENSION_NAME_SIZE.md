[**VK_MAX_EXTENSION_NAME_SIZE**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_EXTENSION_NAME_SIZE.html) — Maximum length of a layer of extension name string

[VK\_MAX\_EXTENSION\_NAME\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_EXTENSION_NAME_SIZE.html) is the length in `char` values of an array containing a layer or extension name string, as returned in [VkLayerProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayerProperties.html)::`layerName`, [VkExtensionProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtensionProperties.html)::`extensionName`, and other queries.

```c
#define VK_MAX_EXTENSION_NAME_SIZE 256U
```

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html)
