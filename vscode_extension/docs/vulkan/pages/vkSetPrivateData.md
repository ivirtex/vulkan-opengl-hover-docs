[**vkSetPrivateData**](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetPrivateData.html) — Associate data with a Vulkan object

To store application-defined data in a slot associated with a Vulkan object, call:

```c
// Provided by VK_VERSION_1_3
VkResult vkSetPrivateData(
    VkDevice device,
    VkObjectType objectType,
    uint64_t objectHandle,
    VkPrivateDataSlot privateDataSlot,
    uint64_t data);
```

```c
// Provided by VK_EXT_private_data
// Equivalent to vkSetPrivateData
VkResult vkSetPrivateDataEXT(
    VkDevice device,
    VkObjectType objectType,
    uint64_t objectHandle,
    VkPrivateDataSlot privateDataSlot,
    uint64_t data);
```

## Parameters

- `device` is the device that created the object.
- `objectType` is a [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) specifying the type of object to associate data with.
- `objectHandle` is a handle to the object to associate data with.
- `privateDataSlot` is a handle to a [VkPrivateDataSlot](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlot.html) specifying location of private data storage.
- `data` is application-defined data to associate the object with. This data will be stored at `privateDataSlot`.

### Valid Usage

- `objectHandle` **must** be `device` or a child of `device`
- `objectHandle` **must** be a valid handle to an object of type `objectType`
- `privateDataSlot` **must** not have been created with [VK\_PRIVATE\_DATA\_SLOT\_CREATE\_BASE\_OBJECT\_HANDLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlagBitsEXT.html)

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_private\_data](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_private_data.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html), [VkPrivateDataSlot](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlot.html)
