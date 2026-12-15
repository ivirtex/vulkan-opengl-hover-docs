[**VkDeviceDiagnosticsConfigCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceDiagnosticsConfigCreateInfoNV.html) — Specify diagnostics config for a Vulkan device

When using the Nsight™ Aftermath SDK, to configure how device crash dumps are created, add a [VkDeviceDiagnosticsConfigCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceDiagnosticsConfigCreateInfoNV.html) structure to the `pNext` chain of the [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) structure.

```c
// Provided by VK_NV_device_diagnostics_config
typedef struct VkDeviceDiagnosticsConfigCreateInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkDeviceDiagnosticsConfigFlagsNV flags;
} VkDeviceDiagnosticsConfigCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkDeviceDiagnosticsConfigFlagBitsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceDiagnosticsConfigFlagBitsNV.html) specifying additional parameters for configuring diagnostic tools.

## See Also

[VK\_NV\_device\_diagnostics\_config](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_diagnostics_config.html), [VkDeviceDiagnosticsConfigFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceDiagnosticsConfigFlagsNV.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
