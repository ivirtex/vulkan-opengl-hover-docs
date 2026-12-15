[**VkPhysicalDeviceFaultPropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFaultPropertiesKHR.html) — Structure describing fault reporting properties for the physical device

The `VkPhysicalDeviceFaultPropertiesKHR` structure is defined as:

```c
// Provided by VK_KHR_device_fault
typedef struct VkPhysicalDeviceFaultPropertiesKHR {
    VkStructureType sType;
    void* pNext;
    uint32_t maxDeviceFaultCount;
} VkPhysicalDeviceFaultPropertiesKHR;
```

## Members

The members of the `VkPhysicalDeviceFaultPropertiesKHR` structure describe the following:

## Description

- `maxDeviceFaultCount` is the maximum number of instances of [VkDeviceFaultInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultInfoKHR.html) that will be retained by the implementation. This **must** be greater than or equal to 1. If the application does not retrieve fault reports and overflow occurs, the oldest fault reports will be overwritten by the most recent record.

If the `VkPhysicalDeviceFaultPropertiesKHR` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_KHR\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_fault.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
