[**vkGetPrivateData**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPrivateData.html) — Retrieve data associated with a Vulkan object

To retrieve application-defined data from a slot associated with a Vulkan object, call:

```c
// Provided by VK_VERSION_1_3
void vkGetPrivateData(
    VkDevice device,
    VkObjectType objectType,
    uint64_t objectHandle,
    VkPrivateDataSlot privateDataSlot,
    uint64_t* pData);
```

```c
// Provided by VK_EXT_private_data
// Equivalent to vkGetPrivateData
void vkGetPrivateDataEXT(
    VkDevice device,
    VkObjectType objectType,
    uint64_t objectHandle,
    VkPrivateDataSlot privateDataSlot,
    uint64_t* pData);
```

## Parameters

- `device` is the device that created the object.
- `objectType` is a [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) specifying the type of object data is associated with.
- `objectHandle` is a handle to the object data is associated with.
- `privateDataSlot` is a handle to a [VkPrivateDataSlot](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlot.html) specifying location of private data pointer storage.
- `pData` is a pointer to specify where application-defined data is returned. If `privateDataSlot` was not created with [VK\_PRIVATE\_DATA\_SLOT\_CREATE\_BASE\_OBJECT\_HANDLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlagBitsEXT.html), `0` will be written in the absence of a previous call to `vkSetPrivateData` using the object specified by `objectHandle`. If `privateDataSlot` was created with [VK\_PRIVATE\_DATA\_SLOT\_CREATE\_BASE\_OBJECT\_HANDLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateFlagBitsEXT.html), the implementation’s base handle for the object is written to `pData`. The base handle is the value of `objectHandle` as received by the implementation after traversal of the dispatch chain.

## Description

> Due to platform details on Android, implementations might not be able to reliably return `0` from calls to `vkGetPrivateData` for [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html) objects on which `vkSetPrivateData` has not previously been called. This erratum is exclusive to the Android platform and objects of type [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html).

### Valid Usage

- `objectHandle` **must** be `device` or a child of `device`
- `objectHandle` **must** be a valid handle to an object of type `objectType`

## See Also

[VK\_EXT\_private\_data](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_private_data.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html), [VkPrivateDataSlot](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlot.html)
