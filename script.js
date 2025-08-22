document.getElementById('payment-form').addEventListener('submit', (e) => {
    e.preventDefault();
    const groceryItem = document.getElementById('grocery-item').value;
    const paymentMethod = document.querySelector('input[name="payment-method"]:checked').value;

    if (groceryItem && paymentMethod) {
        const resultDiv = document.getElementById('result');
        resultDiv.innerText = `You have selected ${groceryItem} and will pay by ${paymentMethod}.`;
    } else {
        alert('Please select a grocery item and payment method.');
    }
});
