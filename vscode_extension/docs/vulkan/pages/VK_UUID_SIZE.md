[**VK_UUID_SIZE**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_UUID_SIZE.html) — Length of a universally unique device or driver build identifier

[VK\_UUID\_SIZE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_UUID_SIZE.html) is the length in `uint8_t` values of an array containing a universally unique device or driver build identifier, as returned in [VkPhysicalDeviceIDProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceIDProperties.html)::`deviceUUID` and [VkPhysicalDeviceIDProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceIDProperties.html)::`driverUUID`.

```c
#define VK_UUID_SIZE 16U
```

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html)
