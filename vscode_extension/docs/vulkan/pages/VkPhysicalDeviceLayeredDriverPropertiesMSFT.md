[**VkPhysicalDeviceLayeredDriverPropertiesMSFT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLayeredDriverPropertiesMSFT.html) — Structure containing information about driver layering for a physical device

The `VkPhysicalDeviceLayeredDriverPropertiesMSFT` structure is defined as:

```c
// Provided by VK_MSFT_layered_driver
typedef struct VkPhysicalDeviceLayeredDriverPropertiesMSFT {
    VkStructureType sType;
    void* pNext;
    VkLayeredDriverUnderlyingApiMSFT underlyingAPI;
} VkPhysicalDeviceLayeredDriverPropertiesMSFT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `underlyingAPI` is a [VkLayeredDriverUnderlyingApiMSFT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayeredDriverUnderlyingApiMSFT.html) value indicating which underlying API is used to implement the layered driver, or [VK\_LAYERED\_DRIVER\_UNDERLYING\_API\_NONE\_MSFT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayeredDriverUnderlyingApiMSFT.html) if the driver is not layered.

## Description

These are properties of the driver layering information of a physical device.

## See Also

[VK\_MSFT\_layered\_driver](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MSFT_layered_driver.html), [VkLayeredDriverUnderlyingApiMSFT](https://docs.vulkan.org/refpages/latest/refpages/source/VkLayeredDriverUnderlyingApiMSFT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
