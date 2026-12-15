[**VkDeviceFaultAddressInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoKHR.html) — Structure specifying GPU virtual address information

The `VkDeviceFaultAddressInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_device_fault
typedef struct VkDeviceFaultAddressInfoKHR {
    VkDeviceFaultAddressTypeKHR addressType;
    VkDeviceAddress reportedAddress;
    VkDeviceSize addressPrecision;
} VkDeviceFaultAddressInfoKHR;
```

```c
// Provided by VK_EXT_device_fault
// Equivalent to VkDeviceFaultAddressInfoKHR
typedef VkDeviceFaultAddressInfoKHR VkDeviceFaultAddressInfoEXT;
```

## Members

- `addressType` is either the type of memory operation that triggered a page fault, or the type of association between an instruction pointer and a fault.
- `reportedAddress` is the GPU virtual address recorded by the device.
- `addressPrecision` is a power of two value that specifies how precisely the device can report the address.

## Description

The combination of `reportedAddress` and `addressPrecision` allow the possible range of addresses to be calculated, such that:

```c++
lower_address = (pInfo->reportedAddress & ~(pInfo->addressPrecision-1))
upper_address = (pInfo->reportedAddress |  (pInfo->addressPrecision-1))
```

> It is valid for the `reportedAddress` to contain a more precise address than indicated by `addressPrecision`. In this case, the value of `reportedAddress` should be treated as an additional hint as to the value of the address that triggered the page fault, or to the value of an instruction pointer.

## See Also

[VK\_EXT\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_fault.html), [VK\_KHR\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_fault.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceFaultAddressTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeKHR.html), [VkDeviceFaultInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultInfoEXT.html), [VkDeviceFaultInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultInfoKHR.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html)
