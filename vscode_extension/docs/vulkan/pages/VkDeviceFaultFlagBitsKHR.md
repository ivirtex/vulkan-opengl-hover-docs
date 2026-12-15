[**VkDeviceFaultFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultFlagBitsKHR.html) — Bits which may be set in a VkDeviceFaultFlagsKHR bitmask

Bits which **can** be set in [VkDeviceFaultInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultInfoKHR.html)::`flags` providing information of the status of the fault reported and which additional fields have been populated by the driver, are:

```c
// Provided by VK_KHR_device_fault
typedef enum VkDeviceFaultFlagBitsKHR {
    VK_DEVICE_FAULT_FLAG_DEVICE_LOST_KHR = 0x00000001,
    VK_DEVICE_FAULT_FLAG_MEMORY_ADDRESS_KHR = 0x00000002,
    VK_DEVICE_FAULT_FLAG_INSTRUCTION_ADDRESS_KHR = 0x00000004,
    VK_DEVICE_FAULT_FLAG_VENDOR_KHR = 0x00000008,
    VK_DEVICE_FAULT_FLAG_WATCHDOG_TIMEOUT_KHR = 0x00000010,
    VK_DEVICE_FAULT_FLAG_OVERFLOW_KHR = 0x00000020,
} VkDeviceFaultFlagBitsKHR;
```

## Description

- [VK\_DEVICE\_FAULT\_FLAG\_DEVICE\_LOST\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultFlagBitsKHR.html) specifies that the fault has resulted in a device lost condition. No subsequent entries will be returned for this device.
- [VK\_DEVICE\_FAULT\_FLAG\_MEMORY\_ADDRESS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultFlagBitsKHR.html) specifies that the fault has associated memory access address information which is stored in the faultAddressInfo field (see [VkDeviceFaultAddressInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoKHR.html)).
- [VK\_DEVICE\_FAULT\_FLAG\_INSTRUCTION\_ADDRESS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultFlagBitsKHR.html) specifies that the fault has an associated instruction address which is stored in the instructionAddressInfo field (see [VkDeviceFaultAddressInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoKHR.html)).
- [VK\_DEVICE\_FAULT\_FLAG\_VENDOR\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultFlagBitsKHR.html) specifies that the fault has associated vendor information stored in the vendorInfo field (see [VkDeviceFaultVendorInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultVendorInfoKHR.html)).
- [VK\_DEVICE\_FAULT\_FLAG\_WATCHDOG\_TIMEOUT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultFlagBitsKHR.html) specifies that the fault was the result of a GPU timeout. Further information **may** be made available using other platform specific extensions via the `pNext` chain of the [VkDeviceFaultInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultInfoKHR.html) structure.
- [VK\_DEVICE\_FAULT\_FLAG\_OVERFLOW\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultFlagBitsKHR.html) specifies that prior faults have occurred, but information about them is no longer available. This typically indicates that faults are occurring more rapidly than the calling application is able to read them back.

## See Also

[VK\_KHR\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_fault.html), [VkDeviceFaultFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultFlagsKHR.html)
