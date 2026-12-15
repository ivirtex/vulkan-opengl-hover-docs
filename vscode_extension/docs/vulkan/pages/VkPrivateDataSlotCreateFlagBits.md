[**VkPrivateDataSlotCreateFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlagBits.html) — Bitmask specifying additional parameters of a private data slot

Bits which **can** be set in [VkPrivateDataSlotCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateInfo.html)::`flags`, specifying additional parameters of a private data slot, are:

```c
// Provided by VK_VERSION_1_3
typedef enum VkPrivateDataSlotCreateFlagBits {
  // Provided by VK_NV_private_data_base_handle
    VK_PRIVATE_DATA_SLOT_CREATE_BASE_OBJECT_HANDLE_BIT_NV = 0x00000001,
} VkPrivateDataSlotCreateFlagBits;
```

```c
// Provided by VK_EXT_private_data
// Equivalent to VkPrivateDataSlotCreateFlagBits
typedef VkPrivateDataSlotCreateFlagBits VkPrivateDataSlotCreateFlagBitsEXT;
```

## Description

- [VK\_PRIVATE\_DATA\_SLOT\_CREATE\_BASE\_OBJECT\_HANDLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlagBitsEXT.html) specifies that calling `vkGetPrivateData` with this slot will return the implementation’s base handle for the object rather than any previously set private data. `vkSetPrivateData` **must** not be called with a slot created with this flag.

## See Also

[VK\_EXT\_private\_data](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_private_data.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkPrivateDataSlotCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlags.html)
