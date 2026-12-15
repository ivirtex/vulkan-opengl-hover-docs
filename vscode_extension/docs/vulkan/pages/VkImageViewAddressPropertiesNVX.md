[**VkImageViewAddressPropertiesNVX**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewAddressPropertiesNVX.html) — Structure specifying the image view for handle queries

The `VkImageViewAddressPropertiesNVX` structure is defined as:

```c
// Provided by VK_NVX_image_view_handle
typedef struct VkImageViewAddressPropertiesNVX {
    VkStructureType sType;
    void* pNext;
    VkDeviceAddress deviceAddress;
    VkDeviceSize size;
} VkImageViewAddressPropertiesNVX;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `deviceAddress` is the device address of the image view.
- `size` is the size in bytes of the image view device memory.

## See Also

[VK\_NVX\_image\_view\_handle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NVX_image_view_handle.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetImageViewAddressNVX](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageViewAddressNVX.html)
