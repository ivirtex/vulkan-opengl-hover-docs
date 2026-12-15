[**VkDeviceFaultAddressTypeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeKHR.html) — Page fault access types

Possible values of [VkDeviceFaultAddressInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoKHR.html)::`addressType` are:

```c
// Provided by VK_KHR_device_fault
typedef enum VkDeviceFaultAddressTypeKHR {
    VK_DEVICE_FAULT_ADDRESS_TYPE_NONE_KHR = 0,
    VK_DEVICE_FAULT_ADDRESS_TYPE_READ_INVALID_KHR = 1,
    VK_DEVICE_FAULT_ADDRESS_TYPE_WRITE_INVALID_KHR = 2,
    VK_DEVICE_FAULT_ADDRESS_TYPE_EXECUTE_INVALID_KHR = 3,
    VK_DEVICE_FAULT_ADDRESS_TYPE_INSTRUCTION_POINTER_UNKNOWN_KHR = 4,
    VK_DEVICE_FAULT_ADDRESS_TYPE_INSTRUCTION_POINTER_INVALID_KHR = 5,
    VK_DEVICE_FAULT_ADDRESS_TYPE_INSTRUCTION_POINTER_FAULT_KHR = 6,
  // Provided by VK_EXT_device_fault
    VK_DEVICE_FAULT_ADDRESS_TYPE_NONE_EXT = VK_DEVICE_FAULT_ADDRESS_TYPE_NONE_KHR,
  // Provided by VK_EXT_device_fault
    VK_DEVICE_FAULT_ADDRESS_TYPE_READ_INVALID_EXT = VK_DEVICE_FAULT_ADDRESS_TYPE_READ_INVALID_KHR,
  // Provided by VK_EXT_device_fault
    VK_DEVICE_FAULT_ADDRESS_TYPE_WRITE_INVALID_EXT = VK_DEVICE_FAULT_ADDRESS_TYPE_WRITE_INVALID_KHR,
  // Provided by VK_EXT_device_fault
    VK_DEVICE_FAULT_ADDRESS_TYPE_EXECUTE_INVALID_EXT = VK_DEVICE_FAULT_ADDRESS_TYPE_EXECUTE_INVALID_KHR,
  // Provided by VK_EXT_device_fault
    VK_DEVICE_FAULT_ADDRESS_TYPE_INSTRUCTION_POINTER_UNKNOWN_EXT = VK_DEVICE_FAULT_ADDRESS_TYPE_INSTRUCTION_POINTER_UNKNOWN_KHR,
  // Provided by VK_EXT_device_fault
    VK_DEVICE_FAULT_ADDRESS_TYPE_INSTRUCTION_POINTER_INVALID_EXT = VK_DEVICE_FAULT_ADDRESS_TYPE_INSTRUCTION_POINTER_INVALID_KHR,
  // Provided by VK_EXT_device_fault
    VK_DEVICE_FAULT_ADDRESS_TYPE_INSTRUCTION_POINTER_FAULT_EXT = VK_DEVICE_FAULT_ADDRESS_TYPE_INSTRUCTION_POINTER_FAULT_KHR,
} VkDeviceFaultAddressTypeKHR;
```

```c
// Provided by VK_EXT_device_fault
// Equivalent to VkDeviceFaultAddressTypeKHR
typedef VkDeviceFaultAddressTypeKHR VkDeviceFaultAddressTypeEXT;
```

## Description

- [VK\_DEVICE\_FAULT\_ADDRESS\_TYPE\_NONE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeEXT.html) specifies that [VkDeviceFaultAddressInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoKHR.html) does not describe a page fault, or an instruction address.
- [VK\_DEVICE\_FAULT\_ADDRESS\_TYPE\_READ\_INVALID\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeEXT.html) specifies that [VkDeviceFaultAddressInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoKHR.html) describes a page fault triggered by an invalid read operation.
- [VK\_DEVICE\_FAULT\_ADDRESS\_TYPE\_WRITE\_INVALID\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeEXT.html) specifies that [VkDeviceFaultAddressInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoKHR.html) describes a page fault triggered by an invalid write operation.
- [VK\_DEVICE\_FAULT\_ADDRESS\_TYPE\_EXECUTE\_INVALID\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeEXT.html) specifies that [VkDeviceFaultAddressInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoKHR.html) describes a page fault triggered by an attempt to execute non-executable memory.
- [VK\_DEVICE\_FAULT\_ADDRESS\_TYPE\_INSTRUCTION\_POINTER\_UNKNOWN\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeEXT.html) specifies an instruction pointer value at the time the fault occurred. This may or may not be related to a fault.
- [VK\_DEVICE\_FAULT\_ADDRESS\_TYPE\_INSTRUCTION\_POINTER\_INVALID\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeEXT.html) specifies an instruction pointer value associated with an invalid instruction fault.
- [VK\_DEVICE\_FAULT\_ADDRESS\_TYPE\_INSTRUCTION\_POINTER\_FAULT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressTypeEXT.html) specifies an instruction pointer value associated with a fault.

> The instruction pointer values recorded may not identify the specific instruction(s) that triggered the fault. The relationship between the instruction pointer reported and triggering instruction will be vendor-specific.

## See Also

[VK\_EXT\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_fault.html), [VK\_KHR\_device\_fault](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_fault.html), [VkDeviceFaultAddressInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceFaultAddressInfoKHR.html)
