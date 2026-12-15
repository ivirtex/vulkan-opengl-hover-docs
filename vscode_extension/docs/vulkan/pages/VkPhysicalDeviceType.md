[**VkPhysicalDeviceType**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceType.html) — Supported physical device types

The physical device types which **may** be returned in [VkPhysicalDeviceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties.html)::`deviceType` are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkPhysicalDeviceType {
    VK_PHYSICAL_DEVICE_TYPE_OTHER = 0,
    VK_PHYSICAL_DEVICE_TYPE_INTEGRATED_GPU = 1,
    VK_PHYSICAL_DEVICE_TYPE_DISCRETE_GPU = 2,
    VK_PHYSICAL_DEVICE_TYPE_VIRTUAL_GPU = 3,
    VK_PHYSICAL_DEVICE_TYPE_CPU = 4,
} VkPhysicalDeviceType;
```

## Description

- [VK\_PHYSICAL\_DEVICE\_TYPE\_OTHER](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceType.html) - the device does not match any other available types.
- [VK\_PHYSICAL\_DEVICE\_TYPE\_INTEGRATED\_GPU](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceType.html) - the device is typically one embedded in or tightly coupled with the host.
- [VK\_PHYSICAL\_DEVICE\_TYPE\_DISCRETE\_GPU](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceType.html) - the device is typically a separate processor connected to the host via an interlink.
- [VK\_PHYSICAL\_DEVICE\_TYPE\_VIRTUAL\_GPU](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceType.html) - the device is typically a virtual node in a virtualization environment.
- [VK\_PHYSICAL\_DEVICE\_TYPE\_CPU](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceType.html) - the device is typically running on the same processors as the host.

The physical device type is advertised for informational purposes only, and does not directly affect the operation of the system. However, the device type **may** correlate with other advertised properties or capabilities of the system, such as how many memory heaps there are.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkPhysicalDeviceProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties.html)
