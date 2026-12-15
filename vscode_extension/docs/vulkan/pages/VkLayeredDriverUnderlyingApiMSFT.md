[**VkLayeredDriverUnderlyingApiMSFT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayeredDriverUnderlyingApiMSFT.html) — Layered driver underlying APIs

Underlying APIs which **may** be returned in [VkPhysicalDeviceLayeredDriverPropertiesMSFT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredDriverPropertiesMSFT.html)::`underlyingAPI` are:

```c
// Provided by VK_MSFT_layered_driver
typedef enum VkLayeredDriverUnderlyingApiMSFT {
    VK_LAYERED_DRIVER_UNDERLYING_API_NONE_MSFT = 0,
    VK_LAYERED_DRIVER_UNDERLYING_API_D3D12_MSFT = 1,
} VkLayeredDriverUnderlyingApiMSFT;
```

## See Also

[VK\_MSFT\_layered\_driver](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MSFT_layered_driver.html), [VkPhysicalDeviceLayeredDriverPropertiesMSFT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredDriverPropertiesMSFT.html)
